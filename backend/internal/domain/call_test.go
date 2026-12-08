package domain

import "testing"

func TestNeedsCall(t *testing.T) {
	cases := []struct {
		n    int64
		last string
		want bool
	}{
		{0, "", true},
		{1, CallReached, false},
		{1, CallInPerson, false},
		{2, CallWrongNumber, false},
		{1, CallNoAnswer, true},
		{3, CallBusy, true},
		{1, CallBackLater, true},
	}
	for _, c := range cases {
		if got := NeedsCall(c.n, c.last); got != c.want {
			t.Errorf("NeedsCall(%d,%q)=%v want %v", c.n, c.last, got, c.want)
		}
	}
}

func TestValidCallOutcome(t *testing.T) {
	if !ValidCallOutcome(CallReached) || ValidCallOutcome("nope") || ValidCallOutcome("") {
		t.Fatal("outcome validation wrong")
	}
}
