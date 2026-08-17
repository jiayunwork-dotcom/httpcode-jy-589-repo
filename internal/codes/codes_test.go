package codes

import "testing"

func TestLookup(t *testing.T) {
	s, ok := Lookup(404)
	if !ok {
		t.Fatalf("expected to find 404")
	}
	if s.Reason != "Not Found" {
		t.Fatalf("expected Not Found, got %q", s.Reason)
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, ok := Lookup(999); ok {
		t.Fatalf("did not expect to find 999")
	}
}

func TestAllNonNil(t *testing.T) {
	all := All()
	if all == nil {
		t.Fatalf("All() returned nil")
	}
}

func TestKnownCount(t *testing.T) {
	if len(All()) < 30 {
		t.Fatalf("expected at least 30 codes, got %d", len(All()))
	}
}
