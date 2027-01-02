package sse_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-sse"
)

func TestReplayEvents_ReturnsUnsentEvents(t *testing.T) {
	t.Parallel()

	store := &memoryStore{
		events: []sse.Event{
			{Event: "message", Data: "first", ID: sse.NewEventID("1")},
			{Event: "message", Data: "second", ID: sse.NewEventID("2")},
			{Event: "message", Data: "third", ID: sse.NewEventID("3")},
		},
	}

	events, err := sse.ReplayEvents(store, sse.NewEventID("1"))
	if err != nil {
		t.Fatalf("ReplayEvents: %v", err)
	}

	if len(events) != 2 || events[0].Data != "second" || events[1].Data != "third" {
		t.Errorf("expected [second third], got %v", events)
	}

	empty, err := sse.ReplayEvents(store, sse.NewEventID("3"))
	if err != nil {
		t.Fatalf("ReplayEvents past the end: %v", err)
	}

	if len(empty) != 0 {
		t.Errorf("expected no events after the last ID, got %v", empty)
	}
}

func TestReplayEvents_StoreError(t *testing.T) {
	t.Parallel()

	events, err := sse.ReplayEvents(failingStore{}, sse.NewEventID(""))
	if err == nil {
		t.Fatal("expected error from failing store")
	}

	if events != nil {
		t.Errorf("expected no events on store error, got %v", events)
	}

	if !strings.Contains(err.Error(), "store unavailable") {
		t.Errorf("error should wrap store failure: %v", err)
	}
}

func TestReplayFilteredEvents_FilteredEventStorePath(t *testing.T) {
	t.Parallel()

	events, err := sse.ReplayFilteredEvents(testStore(), sse.NewEventID("2"),
		func(evt sse.Event) bool { return evt.Event == "message" })
	if err != nil {
		t.Fatalf("ReplayFilteredEvents: %v", err)
	}

	if len(events) != 1 || events[0].Data != "msg2" || events[0].ID != sse.NewEventID("3") {
		t.Errorf("expected [msg2 (id=3)], got %v", events)
	}
}

func TestReplayFilteredEvents_FallbackPath(t *testing.T) {
	t.Parallel()

	store := &memoryStore{
		events: []sse.Event{
			{Event: "message", Data: "msg1", ID: sse.NewEventID("1")},
			{Event: "reaction", Data: "react1", ID: sse.NewEventID("2")},
			{Event: "message", Data: "boom", ID: sse.NewEventID("3")},
			{Event: "message", Data: "msg2", ID: sse.NewEventID("4")},
		},
	}

	events, err := sse.ReplayFilteredEvents(store, sse.NewEventID(""),
		func(evt sse.Event) bool {
			if evt.Data == "boom" {
				panic("predicate explosion")
			}

			return evt.Event == "message"
		})
	if err != nil {
		t.Fatalf("ReplayFilteredEvents fallback: %v", err)
	}

	if len(events) != 2 || events[0].Data != "msg1" || events[1].Data != "msg2" {
		t.Errorf("expected [msg1 msg2], got %v", events)
	}
}

func TestReplayFilteredEvents_NilPredDelegatesToReplayEvents(t *testing.T) {
	t.Parallel()

	events, err := sse.ReplayFilteredEvents(testStore(), sse.NewEventID(""), nil)
	if err != nil {
		t.Fatalf("ReplayFilteredEvents nil pred: %v", err)
	}

	if len(events) != 4 {
		t.Errorf("nil pred should return all 4 events, got %d", len(events))
	}
}

func TestReplayFilteredEvents_StoreError(t *testing.T) {
	t.Parallel()

	if _, err := sse.ReplayFilteredEvents(failingStore{}, sse.NewEventID(""),
		func(evt sse.Event) bool { return true }); err == nil {
		t.Fatal("expected error from failing store")
	}

	if _, err := sse.ReplayFilteredEvents(failingFilteredStore{}, sse.NewEventID(""),
		func(evt sse.Event) bool { return true }); err == nil {
		t.Fatal("expected error from failing filtered store")
	}
}
