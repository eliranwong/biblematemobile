package staticdata

import "testing"

func TestChronologyEvents(t *testing.T) {
	events := Get().BibleEvents
	if len(events) < 20 {
		t.Fatalf("expected a chronology, got %d events", len(events))
	}
	ev := events[0]
	if ev.Year == "" || ev.Event == "" || ev.Reference == "" {
		t.Fatalf("first event is incomplete: %+v", ev)
	}
}
