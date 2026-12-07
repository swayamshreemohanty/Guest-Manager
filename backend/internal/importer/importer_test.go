package importer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

const sampleVCF = "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Sahil Bhai\r\nN:Bhai;Sahil;;;\r\nTEL;TYPE=CELL:+91 98765 43210\r\nTEL;TYPE=HOME:0674 2345678\r\nEND:VCARD\r\n" +
	"BEGIN:VCARD\r\nVERSION:2.1\r\nN;CHARSET=UTF-8;ENCODING=QUOTED-PRINTABLE:=4D=61=75=73=69;;;;\r\nTEL;CELL:98765 43210\r\nEND:VCARD\r\n" +
	"BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Pieter van\r\n  Dijk\r\nitem1.TEL:06 1234 5678\r\nEMAIL:pieter@example.nl\r\nEND:VCARD\r\n"

func TestVCard(t *testing.T) {
	raws, err := VCardParser{}.Parse(strings.NewReader(sampleVCF))
	if err != nil {
		t.Fatal(err)
	}
	if len(raws) != 3 {
		t.Fatalf("got %d contacts, want 3", len(raws))
	}
	if raws[0].FullName != "Sahil Bhai" || len(raws[0].Phones) != 2 {
		t.Errorf("contact 1 = %+v", raws[0])
	}
	if raws[1].FullName != "Mausi" {
		t.Errorf("QP name = %q, want Mausi", raws[1].FullName)
	}
	if raws[2].FullName != "Pieter van Dijk" || raws[2].Email != "pieter@example.nl" {
		t.Errorf("folded contact = %+v", raws[2])
	}

	rows := Normalise(raws, "IN")
	if rows[0].PhoneE164 != "+919876543210" || rows[0].Duplicate {
		t.Errorf("row0 = %+v", rows[0])
	}
	if !rows[2].Duplicate { // Mausi has Sahil's mobile in local format
		t.Errorf("expected duplicate for %+v", rows[2])
	}
	// NL local number parsed with IN default region is not a valid NL number,
	// so it must be flagged for the user to fix the country.
	last := rows[len(rows)-1]
	if last.PhoneRegion == "NL" {
		t.Errorf("local NL number should not resolve to NL with IN default: %+v", last)
	}
	if got := Normalise(raws[2:], "NL"); got[0].PhoneE164 != "+31612345678" || got[0].PhoneRegion != "NL" {
		t.Errorf("NL default region = %+v", got[0])
	}
}

func TestCSVGoogleExport(t *testing.T) {
	data := "\xef\xbb\xbfGiven Name,Family Name,E-mail 1 - Value,Phone 1 - Type,Phone 1 - Value\n" +
		"Rina,Das,s@example.com,Mobile,+91 99370 12345 ::: +1 415 555 0100\n" +
		",,,,\n"
	raws, err := CSVParser{}.Parse(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(raws) != 1 || raws[0].FullName != "Rina Das" || len(raws[0].Phones) != 2 || raws[0].Email != "s@example.com" {
		t.Fatalf("got %+v", raws)
	}
	rows := Normalise(raws, "IN")
	if rows[1].PhoneRegion != "US" {
		t.Errorf("US number region = %s", rows[1].PhoneRegion)
	}
}

func TestCSVNoPhoneColumn(t *testing.T) {
	if _, err := (CSVParser{}).Parse(strings.NewReader("Name,City\nA,B\n")); err == nil {
		t.Fatal("expected error for missing phone column")
	}
}

func TestXLSX(t *testing.T) {
	f := excelize.NewFile()
	_ = f.SetSheetRow("Sheet1", "A1", &[]any{"Name", "Mobile"})
	_ = f.SetSheetRow("Sheet1", "A2", &[]any{"Rina Mausi", "9437012345"})
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	raws, err := XLSXParser{}.Parse(&buf)
	if err != nil {
		t.Fatal(err)
	}
	rows := Normalise(raws, "IN")
	if len(rows) != 1 || rows[0].PhoneE164 != "+919437012345" || !rows[0].Valid {
		t.Fatalf("got %+v", rows)
	}
}

func TestParserFor(t *testing.T) {
	for name, want := range map[string]string{"a.VCF": "vcf", "b.csv": "csv", "c.xlsx": "xlsx"} {
		p, err := ParserFor(name)
		if err != nil || p.Source() != want {
			t.Errorf("ParserFor(%s) = %v, %v", name, p, err)
		}
	}
	if _, err := ParserFor("x.pdf"); err == nil {
		t.Error("expected error for pdf")
	}
}

// Matches what the web app's contactsToVcf builds from the phone's Contact Picker.
func TestVCardFromContactPicker(t *testing.T) {
	vcf := "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Test Picker\\, Aunty\r\nTEL:+91 98765 00001\r\nTEL:98765 00002\r\nEND:VCARD\r\n" +
		"BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Dutch Friend\r\nTEL:+31 6 12345678\r\nEMAIL:d@example.com\r\nEND:VCARD\r\n"
	raws, err := VCardParser{}.Parse(strings.NewReader(vcf))
	if err != nil {
		t.Fatal(err)
	}
	if len(raws) != 2 {
		t.Fatalf("got %d contacts, want 2", len(raws))
	}
	if raws[0].FullName != "Test Picker, Aunty" || len(raws[0].Phones) != 2 || raws[0].Phones[1] != "98765 00002" {
		t.Errorf("first contact = %+v", raws[0])
	}
	if raws[1].FullName != "Dutch Friend" || raws[1].Phones[0] != "+31 6 12345678" || raws[1].Email != "d@example.com" {
		t.Errorf("second contact = %+v", raws[1])
	}
}
