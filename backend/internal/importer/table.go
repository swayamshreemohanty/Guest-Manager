package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

// CSVParser reads CSV exports (Google Contacts, Outlook, hand-made sheets).
type CSVParser struct{}

func (CSVParser) Source() string { return "csv" }

func (CSVParser) Parse(r io.Reader) ([]RawContact, error) {
	cr := csv.NewReader(stripBOM(r))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}
	return fromTable(rows)
}

// XLSXParser reads the first sheet of an Excel workbook.
type XLSXParser struct{}

func (XLSXParser) Source() string { return "xlsx" }

func (XLSXParser) Parse(r io.Reader) ([]RawContact, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("open xlsx: %w", err)
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("workbook has no sheets")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	return fromTable(rows)
}

type columns struct {
	name, first, middle, last, email int
	phones                           []int
}

// detectColumns maps header names to roles. Headers are matched loosely so
// Google, Outlook and hand-made sheets all work.
func detectColumns(header []string) (columns, error) {
	c := columns{name: -1, first: -1, middle: -1, last: -1, email: -1}
	for i, h := range header {
		k := strings.ToLower(strings.TrimSpace(h))
		switch {
		case k == "name" || k == "full name" || k == "display name" || k == "contact name" || k == "guest":
			c.name = i
		case k == "first name" || k == "given name" || k == "firstname":
			c.first = i
		case k == "middle name" || k == "additional name":
			c.middle = i
		case k == "last name" || k == "family name" || k == "surname" || k == "lastname":
			c.last = i
		case strings.Contains(k, "e-mail") || strings.Contains(k, "email"):
			if c.email < 0 && !strings.Contains(k, "type") && !strings.Contains(k, "label") {
				c.email = i
			}
		case strings.Contains(k, "phone") || strings.Contains(k, "mobile") || strings.Contains(k, "number") ||
			strings.Contains(k, "whatsapp") || k == "tel" || k == "contact":
			if !strings.Contains(k, "type") && !strings.Contains(k, "label") {
				c.phones = append(c.phones, i)
			}
		}
	}
	if len(c.phones) == 0 {
		return c, errors.New("no phone column found: name one column Phone, Mobile or Number")
	}
	return c, nil
}

func fromTable(rows [][]string) ([]RawContact, error) {
	if len(rows) < 2 {
		return nil, errors.New("file has no data rows")
	}
	cols, err := detectColumns(rows[0])
	if err != nil {
		return nil, err
	}
	get := func(row []string, i int) string {
		if i < 0 || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}
	var out []RawContact
	for i, row := range rows[1:] {
		rc := RawContact{Row: i + 2, Email: get(row, cols.email)}
		rc.FullName = get(row, cols.name)
		if rc.FullName == "" {
			rc.FullName = strings.Join(strings.Fields(get(row, cols.first)+" "+get(row, cols.middle)+" "+get(row, cols.last)), " ")
		}
		for _, pi := range cols.phones {
			// Google exports pack several numbers as "a ::: b".
			for _, p := range strings.Split(get(row, pi), ":::") {
				if p = strings.TrimSpace(p); p != "" {
					rc.Phones = append(rc.Phones, p)
				}
			}
		}
		if len(rc.Phones) > 0 || rc.FullName != "" {
			out = append(out, rc)
		}
	}
	return out, nil
}

func stripBOM(r io.Reader) io.Reader {
	buf := make([]byte, 3)
	n, _ := io.ReadFull(r, buf)
	if n == 3 && buf[0] == 0xEF && buf[1] == 0xBB && buf[2] == 0xBF {
		return r
	}
	return io.MultiReader(strings.NewReader(string(buf[:n])), r)
}
