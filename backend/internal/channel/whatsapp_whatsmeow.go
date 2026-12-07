package channel

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // decode PNG invitations for thumbnails
	"log/slog"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"

	"github.com/swayam/guest-manager/internal/domain"
)

// Manager keeps one whatsmeow client per linked row in user_whatsapp_devices.
// It implements domain.Channel ("whatsapp") and domain.WhatsAppLinker.
type Manager struct {
	container *sqlstore.Container
	devices   domain.DeviceStateSink
	receipts  domain.ReceiptSink
	log       *slog.Logger

	mu      sync.RWMutex
	clients map[uuid.UUID]*whatsmeow.Client

	uploadMu sync.Mutex
	uploads  map[string]cachedUpload // device + sha256 → upload, reused for a whole campaign
}

type cachedUpload struct {
	resp    whatsmeow.UploadResponse
	expires time.Time
}

// NewManager opens whatsmeow's session store on the app database and
// upgrades its tables.
func NewManager(ctx context.Context, sqlDB *sql.DB, devices domain.DeviceStateSink, receipts domain.ReceiptSink, log *slog.Logger) (*Manager, error) {
	wlog := slogLogger{l: log.With("component", "whatsmeow")}
	c := sqlstore.NewWithDB(sqlDB, "postgres", wlog)
	if err := c.Upgrade(ctx); err != nil {
		return nil, fmt.Errorf("whatsmeow store upgrade: %w", err)
	}
	// Shown on the phone under Settings → Linked devices. Applied when a
	// device pairs, so numbers linked earlier keep their old name until re-linked.
	store.DeviceProps.Os = proto.String("Guest Manager")
	store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_DESKTOP.Enum()
	return &Manager{
		container: c, devices: devices, receipts: receipts, log: log,
		clients: map[uuid.UUID]*whatsmeow.Client{}, uploads: map[string]cachedUpload{},
	}, nil
}

// Start connects every linked or paused device.
func (m *Manager) Start(ctx context.Context, active []domain.WhatsAppDevice) {
	for _, d := range active {
		jid, err := types.ParseJID(d.JID)
		if err != nil {
			m.log.Warn("bad device jid", "device", d.ID, "jid", d.JID)
			continue
		}
		dev, err := m.container.GetDevice(ctx, jid)
		if err != nil || dev == nil {
			m.log.Warn("whatsapp session missing, marking logged out", "device", d.ID, "err", err)
			_ = m.devices.MarkDeviceLoggedOut(ctx, d.JID)
			continue
		}
		cli := m.newClient(d.ID, dev)
		m.set(d.ID, cli)
		if err := cli.Connect(); err != nil {
			m.log.Error("whatsapp connect failed", "device", d.ID, "err", err)
		} else {
			m.log.Info("whatsapp device connecting", "device", d.ID, "phone", strings.Split(d.JID, ":")[0])
		}
	}
}

// Close disconnects every client.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.clients {
		c.Disconnect()
	}
}

func (m *Manager) set(id uuid.UUID, c *whatsmeow.Client) {
	m.mu.Lock()
	if old := m.clients[id]; old != nil && old != c {
		old.Disconnect()
	}
	m.clients[id] = c
	m.mu.Unlock()
}

func (m *Manager) get(id uuid.UUID) *whatsmeow.Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.clients[id]
}

func (m *Manager) drop(id uuid.UUID) *whatsmeow.Client {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.clients[id]
	delete(m.clients, id)
	return c
}

func (m *Manager) newClient(deviceID uuid.UUID, dev *store.Device) *whatsmeow.Client {
	cli := whatsmeow.NewClient(dev, slogLogger{l: m.log.With("component", "whatsmeow", "device", deviceID)})
	cli.AddEventHandler(func(evt any) { m.handle(deviceID, cli, evt) })
	return cli
}

func (m *Manager) handle(deviceID uuid.UUID, cli *whatsmeow.Client, evt any) {
	ctx := context.Background()
	switch e := evt.(type) {
	case *events.PairSuccess:
		m.log.Info("whatsapp paired", "device", deviceID, "platform", e.Platform)
		if err := m.devices.MarkDeviceLinked(ctx, deviceID, e.ID.String()); err != nil {
			m.log.Error("mark device linked", "device", deviceID, "err", err)
		}
		m.set(deviceID, cli)
	case *events.LoggedOut:
		m.log.Warn("whatsapp logged out", "device", deviceID, "reason", e.Reason)
		if id := cli.Store.ID; id != nil {
			_ = m.devices.MarkDeviceLoggedOut(ctx, id.String())
		}
		if m.get(deviceID) == cli {
			m.drop(deviceID)
		}
	case *events.Receipt:
		var status string
		switch e.Type {
		case types.ReceiptTypeDelivered:
			status = "delivered"
		case types.ReceiptTypeRead:
			status = "read"
		default:
			return
		}
		if e.IsFromMe && e.Type == types.ReceiptTypeDelivered {
			return // our own other devices acknowledging
		}
		ids := make([]string, len(e.MessageIDs))
		for i, id := range e.MessageIDs {
			ids[i] = string(id)
		}
		m.receipts.OnReceipt(ctx, ids, status, e.Timestamp)
	case *events.Connected:
		m.log.Info("whatsapp connected", "device", deviceID)
	case *events.Disconnected:
		m.log.Info("whatsapp disconnected", "device", deviceID)
	case *events.TemporaryBan:
		m.log.Error("whatsapp temporary ban", "device", deviceID, "ban", e.String())
	}
}

// Pair starts a QR login for a device row. The stream ends with success,
// timeout or error; cancelling ctx before success abandons the pairing.
func (m *Manager) Pair(ctx context.Context, deviceID uuid.UUID, previousJID string) (<-chan domain.PairEvent, error) {
	if old := m.drop(deviceID); old != nil {
		old.Disconnect()
	}
	if previousJID != "" {
		if jid, err := types.ParseJID(previousJID); err == nil {
			if dev, err := m.container.GetDevice(ctx, jid); err == nil && dev != nil {
				_ = dev.Delete(ctx)
			}
		}
	}
	cli := m.newClient(deviceID, m.container.NewDevice())
	qr, err := cli.GetQRChannel(ctx)
	if err != nil {
		return nil, err
	}
	if err := cli.Connect(); err != nil {
		return nil, fmt.Errorf("connect to WhatsApp: %w", err)
	}
	out := make(chan domain.PairEvent, 4)
	go func() {
		defer close(out)
		for item := range qr {
			switch item.Event {
			case whatsmeow.QRChannelEventCode:
				out <- domain.PairEvent{Type: "code", Code: item.Code, Timeout: int(item.Timeout.Seconds())}
			case whatsmeow.QRChannelSuccess.Event:
				jid := ""
				if cli.Store.ID != nil {
					jid = cli.Store.ID.String()
				}
				out <- domain.PairEvent{Type: "success", JID: jid}
				return
			case whatsmeow.QRChannelTimeout.Event:
				out <- domain.PairEvent{Type: "timeout"}
				return
			default:
				msg := item.Event
				if item.Error != nil {
					msg = item.Error.Error()
				}
				out <- domain.PairEvent{Type: "error", Error: msg}
				cli.Disconnect()
				return
			}
		}
	}()
	return out, nil
}

// Unlink logs the device out of WhatsApp (it disappears from Linked devices
// on the phone) and deletes its session.
func (m *Manager) Unlink(ctx context.Context, deviceID uuid.UUID, jid string) error {
	if cli := m.drop(deviceID); cli != nil {
		if cli.Store.ID != nil {
			if err := cli.Logout(ctx); err != nil {
				m.log.Warn("whatsapp logout failed, deleting session locally", "device", deviceID, "err", err)
				cli.Disconnect()
				_ = cli.Store.Delete(ctx)
			}
			return nil
		}
		cli.Disconnect()
	}
	if jid == "" {
		return nil
	}
	parsed, err := types.ParseJID(jid)
	if err != nil {
		return nil
	}
	if dev, err := m.container.GetDevice(ctx, parsed); err == nil && dev != nil {
		return dev.Delete(ctx)
	}
	return nil
}

func (m *Manager) IsConnected(deviceID uuid.UUID) bool {
	c := m.get(deviceID)
	return c != nil && c.IsConnected() && c.IsLoggedIn()
}

// --- domain.Channel ---

func (m *Manager) Name() string { return WhatsApp }

func (m *Manager) Capabilities() domain.Capabilities {
	return domain.Capabilities{SupportsImage: true, SupportsVideo: true, SupportsSchedule: true, MaxTextLen: 1024}
}

func (m *Manager) Send(ctx context.Context, to domain.Recipient, msg domain.RenderedMessage) (domain.SendResult, error) {
	cli := m.get(msg.SenderDeviceID)
	if cli == nil {
		return domain.SendResult{}, domain.ErrChannelNotLinked
	}
	if !cli.IsConnected() || !cli.IsLoggedIn() {
		return domain.SendResult{}, domain.ErrChannelNotConnected
	}
	phone := strings.TrimPrefix(to.PhoneE164, "+")
	res, err := cli.IsOnWhatsApp(ctx, []string{"+" + phone})
	if err != nil {
		return domain.SendResult{}, fmt.Errorf("check number on WhatsApp: %w", err)
	}
	if len(res) == 0 || !res[0].IsIn {
		return domain.SendResult{}, domain.ErrRecipientNotOnChannel
	}
	jid := res[0].JID

	// Build every message first (uploads may take a while), then type and send.
	var parts []*waE2E.Message
	var image, video *domain.MediaRef
	for i := range msg.Media {
		switch msg.Media[i].Kind {
		case "image":
			if image == nil {
				image = &msg.Media[i]
			}
		case "video":
			if video == nil {
				video = &msg.Media[i]
			}
		}
	}
	if image != nil {
		p, err := m.imageMessage(ctx, cli, msg.SenderDeviceID, *image, msg.Text)
		if err != nil {
			return domain.SendResult{}, err
		}
		parts = append(parts, p)
	}
	if video != nil {
		caption := ""
		if image == nil {
			caption = msg.Text
		}
		p, err := m.videoMessage(ctx, cli, msg.SenderDeviceID, *video, caption)
		if err != nil {
			return domain.SendResult{}, err
		}
		parts = append(parts, p)
	}
	if len(parts) == 0 {
		parts = append(parts, &waE2E.Message{Conversation: proto.String(msg.Text)})
	}

	// Look human: "typing…" for 1–3 s.
	_ = cli.SendChatPresence(ctx, jid, types.ChatPresenceComposing, types.ChatPresenceMediaText)
	t := time.NewTimer(time.Second + rand.N(2*time.Second))
	select {
	case <-ctx.Done():
		t.Stop()
		return domain.SendResult{}, ctx.Err()
	case <-t.C:
	}
	_ = cli.SendChatPresence(ctx, jid, types.ChatPresencePaused, types.ChatPresenceMediaText)

	var first string
	for i, p := range parts {
		resp, err := cli.SendMessage(ctx, jid, p)
		if err != nil {
			if i == 0 {
				return domain.SendResult{}, fmt.Errorf("send: %w", err)
			}
			m.log.Warn("follow-up media failed", "device", msg.SenderDeviceID, "err", err)
			break
		}
		if i == 0 {
			first = string(resp.ID)
		}
	}
	return domain.SendResult{ProviderMessageID: first}, nil
}

func (m *Manager) upload(ctx context.Context, cli *whatsmeow.Client, device uuid.UUID, ref domain.MediaRef, data []byte, kind whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
	key := device.String() + ":" + ref.CacheKey
	m.uploadMu.Lock()
	defer m.uploadMu.Unlock() // also serialises concurrent first uploads of the same file
	if c, ok := m.uploads[key]; ok && ref.CacheKey != "" && time.Now().Before(c.expires) {
		return c.resp, nil
	}
	resp, err := cli.Upload(ctx, data, kind)
	if err != nil {
		return resp, fmt.Errorf("upload media: %w", err)
	}
	m.uploads[key] = cachedUpload{resp: resp, expires: time.Now().Add(12 * time.Hour)}
	return resp, nil
}

func (m *Manager) imageMessage(ctx context.Context, cli *whatsmeow.Client, device uuid.UUID, ref domain.MediaRef, caption string) (*waE2E.Message, error) {
	data, err := os.ReadFile(ref.Path)
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	up, err := m.upload(ctx, cli, device, ref, data, whatsmeow.MediaImage)
	if err != nil {
		return nil, err
	}
	im := &waE2E.ImageMessage{
		Caption: proto.String(caption), Mimetype: proto.String(ref.MimeType),
		URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath), MediaKey: up.MediaKey,
		FileEncSHA256: up.FileEncSHA256, FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
	}
	if w, h, thumb := thumbnail(data); thumb != nil {
		im.Width, im.Height, im.JPEGThumbnail = proto.Uint32(w), proto.Uint32(h), thumb
	}
	return &waE2E.Message{ImageMessage: im}, nil
}

func (m *Manager) videoMessage(ctx context.Context, cli *whatsmeow.Client, device uuid.UUID, ref domain.MediaRef, caption string) (*waE2E.Message, error) {
	data, err := os.ReadFile(ref.Path)
	if err != nil {
		return nil, fmt.Errorf("read video: %w", err)
	}
	up, err := m.upload(ctx, cli, device, ref, data, whatsmeow.MediaVideo)
	if err != nil {
		return nil, err
	}
	vm := &waE2E.VideoMessage{
		Mimetype: proto.String(ref.MimeType),
		URL:      proto.String(up.URL), DirectPath: proto.String(up.DirectPath), MediaKey: up.MediaKey,
		FileEncSHA256: up.FileEncSHA256, FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength),
	}
	if caption != "" {
		vm.Caption = proto.String(caption)
	}
	return &waE2E.Message{VideoMessage: vm}, nil
}

// thumbnail returns the image size and a small JPEG preview (≤72 px wide)
// that WhatsApp shows before the full image downloads.
func thumbnail(data []byte) (uint32, uint32, []byte) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return 0, 0, nil
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return 0, 0, nil
	}
	tw := 72
	if w < tw {
		tw = w
	}
	th := max(1, h*tw/w)
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			dst.Set(x, y, src.At(b.Min.X+x*w/tw, b.Min.Y+y*h/th))
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 70}); err != nil {
		return uint32(w), uint32(h), nil
	}
	return uint32(w), uint32(h), buf.Bytes()
}

// IsPermanent reports whether a send error should not be retried.
func IsPermanent(err error) bool {
	return errors.Is(err, domain.ErrRecipientNotOnChannel) || errors.Is(err, domain.ErrChannelNotLinked) ||
		errors.Is(err, domain.ErrValidation)
}

// slogLogger adapts slog to whatsmeow's logger (debug output is dropped).
type slogLogger struct{ l *slog.Logger }

func (s slogLogger) Errorf(msg string, args ...any) { s.l.Error(fmt.Sprintf(msg, args...)) }
func (s slogLogger) Warnf(msg string, args ...any)  { s.l.Warn(fmt.Sprintf(msg, args...)) }
func (s slogLogger) Infof(msg string, args ...any)  { s.l.Info(fmt.Sprintf(msg, args...)) }
func (s slogLogger) Debugf(string, ...any)          {}
func (s slogLogger) Sub(module string) waLog.Logger {
	return slogLogger{l: s.l.With("module", module)}
}
