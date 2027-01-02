package sseparse_test

import (
	"testing"

	"github.com/larsartmann/go-sse/sseparse"
)

func TestFindByType(t *testing.T) {
	t.Parallel()

	events := []sseparse.Event{
		{Type: "feed", DataLines: []string{"1"}},
		{Type: "alert", DataLines: []string{"2"}},
	}

	evt, ok := sseparse.FindByType(events, "alert")
	if !ok || evt.Data() != "2" {
		t.Errorf("FindByType(alert): got (%v, %v)", evt, ok)
	}

	if _, ok := sseparse.FindByType(events, "missing"); ok {
		t.Error("FindByType(missing) should not be found")
	}
}

func TestFilterByType(t *testing.T) {
	t.Parallel()

	events := []sseparse.Event{
		{Type: "feed"},
		{Type: "alert"},
		{Type: "feed"},
	}

	feed := sseparse.FilterByType(events, "feed")
	if len(feed) != 2 {
		t.Errorf("FilterByType(feed): got %d, want 2", len(feed))
	}

	if len(events) != 3 {
		t.Errorf("FilterByType must not mutate the input: got %d, want 3", len(events))
	}
}

func TestEvent_String(t *testing.T) {
	t.Parallel()

	full := sseparse.Event{Type: "feed", ID: "1", Retry: 2, DataLines: []string{"a", "b"}}
	if got := full.String(); got != "Event{type=feed id=1 retry=2 datalines=2}" {
		t.Errorf("String(): got %q", got)
	}

	plain := sseparse.Event{Type: "feed"}
	if got := plain.String(); got != "Event{type=feed datalines=0}" {
		t.Errorf("String(): got %q", got)
	}

	if got := sseparse.EventsString(nil); got != "(no events)" {
		t.Errorf("EventsString(nil): got %q", got)
	}
}
