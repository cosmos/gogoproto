package types

import "testing"

func TestIsNilMessageReturnsFalse(t *testing.T) {
	a := &Any{TypeUrl: "type.googleapis.com/"}
	if Is(a, nil) {
		t.Fatalf("Is(%q, nil) returned true, want false", a.TypeUrl)
	}
}
