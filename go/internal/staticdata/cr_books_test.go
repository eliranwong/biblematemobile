package staticdata

import "testing"

func TestCRBooksMapsTreasuryLuke(t *testing.T) {
	books := Get().CRBooks
	if books["490"] != 42 {
		t.Fatalf("ScrollMapper 490 should be Luke (42), got %d", books["490"])
	}
	if books["500"] != 43 {
		t.Fatalf("ScrollMapper 500 should be John (43), got %d", books["500"])
	}
}
