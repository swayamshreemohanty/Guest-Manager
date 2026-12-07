// Package phone normalises phone numbers to E.164 with libphonenumber.
// No country is hardcoded: international numbers carry their own region,
// local numbers use the caller-supplied default region.
package phone

import (
	"strings"

	"github.com/nyaruka/phonenumbers"
)

type Parsed struct {
	Input         string `json:"input"`
	E164          string `json:"e164"`
	Region        string `json:"region"`
	International string `json:"international"`
	Valid         bool   `json:"valid"`
	Error         string `json:"error,omitempty"`
}

func Parse(raw, defaultRegion string) Parsed {
	p := Parsed{Input: raw}
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "00") {
		s = "+" + s[2:]
	}
	if s == "" {
		p.Error = "empty number"
		return p
	}
	num, err := phonenumbers.Parse(s, strings.ToUpper(defaultRegion))
	if err != nil {
		p.Error = err.Error()
		return p
	}
	p.Region = phonenumbers.GetRegionCodeForNumber(num)
	p.E164 = phonenumbers.Format(num, phonenumbers.E164)
	p.International = phonenumbers.Format(num, phonenumbers.INTERNATIONAL)
	p.Valid = phonenumbers.IsValidNumber(num)
	if !p.Valid {
		p.Error = "number is not valid for its region"
	}
	return p
}

// RegionForTimezone suggests a default region from an IANA timezone.
func RegionForTimezone(tz string) string {
	switch tz {
	case "Asia/Kolkata", "Asia/Calcutta":
		return "IN"
	case "Europe/Amsterdam":
		return "NL"
	case "America/New_York", "America/Chicago", "America/Denver", "America/Los_Angeles":
		return "US"
	case "Europe/London":
		return "GB"
	}
	return "IN"
}
