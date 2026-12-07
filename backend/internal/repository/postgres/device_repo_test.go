package postgres

import "testing"

func TestPhoneFromJID(t *testing.T) {
	for in, want := range map[string]string{
		"919876543210:12@s.whatsapp.net":  "+919876543210",
		"31612345678@s.whatsapp.net":      "+31612345678",
		"919876543210.0:3@s.whatsapp.net": "+919876543210",
		"":                                "",
	} {
		if got := PhoneFromJID(in); got != want {
			t.Errorf("PhoneFromJID(%q) = %q, want %q", in, got, want)
		}
	}
}
