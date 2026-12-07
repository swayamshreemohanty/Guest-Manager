package phone

import "testing"

func TestParse(t *testing.T) {
	cases := []struct{ in, region, e164, gotRegion string }{
		{"+1 415 555 0100", "IN", "+14155550100", "US"},
		{"06 1234 5678", "NL", "+31612345678", "NL"},
		{"98765 43210", "IN", "+919876543210", "IN"},
		{"0031 6 12345678", "IN", "+31612345678", "NL"},
		{"(415) 555-0100", "US", "+14155550100", "US"},
	}
	for _, c := range cases {
		p := Parse(c.in, c.region)
		if p.E164 != c.e164 || p.Region != c.gotRegion {
			t.Errorf("Parse(%q,%q) = %+v, want %s/%s", c.in, c.region, p, c.e164, c.gotRegion)
		}
	}
	if p := Parse("abc", "IN"); p.Valid {
		t.Errorf("expected invalid for abc")
	}
}
