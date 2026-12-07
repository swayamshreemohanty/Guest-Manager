package importer

import (
	"bufio"
	"io"
	"strings"
)

// VCardParser reads vCard 2.1/3.0/4.0 exports from Android and iPhone.
type VCardParser struct{}

func (VCardParser) Source() string { return "vcf" }

func (VCardParser) Parse(r io.Reader) ([]RawContact, error) {
	lines, err := unfold(r)
	if err != nil {
		return nil, err
	}
	var out []RawContact
	var cur *RawContact
	var nField string
	n := 0
	for _, line := range lines {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		params := strings.Split(key, ";")
		name := strings.ToUpper(params[0])
		if i := strings.LastIndex(name, "."); i >= 0 { // item1.TEL
			name = name[i+1:]
		}
		switch name {
		case "BEGIN":
			n++
			cur = &RawContact{Row: n}
			nField = ""
		case "END":
			if cur != nil {
				if cur.FullName == "" && nField != "" {
					cur.FullName = nameFromN(nField)
				}
				out = append(out, *cur)
			}
			cur = nil
		case "FN":
			if cur != nil {
				cur.FullName = decodeValue(params, val)
			}
		case "N":
			nField = decodeValue(params, val)
		case "TEL":
			if cur != nil {
				cur.Phones = append(cur.Phones, strings.TrimPrefix(strings.TrimSpace(val), "tel:"))
			}
		case "EMAIL":
			if cur != nil && cur.Email == "" {
				cur.Email = strings.TrimSpace(val)
			}
		}
	}
	return out, nil
}

// unfold joins RFC 6350 folded lines and quoted-printable soft breaks.
func unfold(r io.Reader) ([]string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	var lines []string
	for sc.Scan() {
		l := strings.TrimRight(sc.Text(), "\r")
		switch {
		case len(lines) > 0 && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")):
			lines[len(lines)-1] += l[1:]
		case len(lines) > 0 && strings.HasSuffix(lines[len(lines)-1], "=") &&
			strings.Contains(strings.ToUpper(lines[len(lines)-1]), "QUOTED-PRINTABLE"):
			lines[len(lines)-1] = strings.TrimSuffix(lines[len(lines)-1], "=") + l
		default:
			lines = append(lines, l)
		}
	}
	return lines, sc.Err()
}

func decodeValue(params []string, val string) string {
	for _, p := range params[1:] {
		if strings.EqualFold(p, "ENCODING=QUOTED-PRINTABLE") {
			return strings.TrimSpace(decodeQP(val))
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(val, `\,`, ","))
}

func decodeQP(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '=' && i+2 < len(s) {
			if v, ok := hexByte(s[i+1], s[i+2]); ok {
				b.WriteByte(v)
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func hexByte(a, c byte) (byte, bool) {
	h := func(x byte) (byte, bool) {
		switch {
		case x >= '0' && x <= '9':
			return x - '0', true
		case x >= 'A' && x <= 'F':
			return x - 'A' + 10, true
		case x >= 'a' && x <= 'f':
			return x - 'a' + 10, true
		}
		return 0, false
	}
	hi, ok1 := h(a)
	lo, ok2 := h(c)
	return hi<<4 | lo, ok1 && ok2
}

// nameFromN turns "Last;First;Middle;Prefix;Suffix" into "First Middle Last".
func nameFromN(n string) string {
	p := strings.Split(n, ";")
	for len(p) < 3 {
		p = append(p, "")
	}
	return strings.Join(strings.Fields(strings.Join([]string{p[3%len(p)], p[1], p[2], p[0]}, " ")), " ")
}
