package sseparse_test

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/larsartmann/go-sse/sseparse"
)

func TestStreamReader_SequentialReads(t *testing.T) {
	t.Parallel()

	const wire = "event: connected\ndata: connected\n\n" +
		"event: sync:ack\ndata: {\"commandId\":\"42\",\"status\":\"confirmed\"}\n\n" +
		"event: report-updated\ndata: 2026-08-22\n\n"

	reader := sseparse.NewStreamReader(strings.NewReader(wire))

	evt1, err := reader.Next()
	if err != nil {
		t.Fatalf("first Next: %v", err)
	}

	if evt1.Type != "connected" {
		t.Errorf("event[0].Type: got %q, want %q", evt1.Type, "connected")
	}

	if evt1.Data() != "connected" {
		t.Errorf("event[0].Data: got %q, want %q", evt1.Data(), "connected")
	}

	evt2, err := reader.Next()
	if err != nil {
		t.Fatalf("second Next: %v", err)
	}

	if evt2.Type != "sync:ack" {
		t.Errorf("event[1].Type: got %q, want %q", evt2.Type, "sync:ack")
	}

	evt3, err := reader.Next()
	if err != nil {
		t.Fatalf("third Next: %v", err)
	}

	if evt3.Type != "report-updated" {
		t.Errorf("event[2].Type: got %q, want %q", evt3.Type, "report-updated")
	}

	_, err = reader.Next()
	if !errors.Is(err, io.EOF) {
		t.Errorf("after all events: got %v, want io.EOF", err)
	}
}

func TestStreamReader_PreservesBufferedData(t *testing.T) {
	t.Parallel()

	const wire = "data: 1\n\ndata: 2\n\ndata: 3\n\ndata: 4\n\n"

	reader := sseparse.NewStreamReader(strings.NewReader(wire))

	for i := 1; i <= 4; i++ {
		evt, err := reader.Next()
		if err != nil {
			t.Fatalf("Next #%d: %v", i, err)
		}

		want := strconv.Itoa(i)
		if got := evt.Data(); got != want {
			t.Errorf("event #%d: got %q, want %q", i, got, want)
		}
	}

	_, err := reader.Next()
	if !errors.Is(err, io.EOF) {
		t.Errorf("after all events: got %v, want io.EOF", err)
	}
}

func TestStreamReader_DatalessFramesSkipped(t *testing.T) {
	t.Parallel()

	const wire = ": heartbeat\n\n" +
		"id: 7\n\n" +
		"event: real\ndata: payload\n\n"

	reader := sseparse.NewStreamReader(strings.NewReader(wire))

	evt, err := reader.Next()
	if err != nil {
		t.Fatalf("Next: %v", err)
	}

	if evt.Type != "real" {
		t.Errorf("type: got %q, want %q", evt.Type, "real")
	}

	if evt.ID != "7" {
		t.Errorf("id (sticky): got %q, want %q", evt.ID, "7")
	}

	_, err = reader.Next()
	if !errors.Is(err, io.EOF) {
		t.Errorf("after one event: got %v, want io.EOF", err)
	}
}

func TestStreamReader_FailingReader(t *testing.T) {
	t.Parallel()

	reader := sseparse.NewStreamReader(failingReader{})

	_, err := reader.Next()
	if err == nil {
		t.Fatal("expected error from StreamReader with failing reader")
	}

	if !errors.Is(err, errTestReadFailure) {
		t.Errorf("scan failure should wrap the underlying reader error: got %v", err)
	}

	if evt, ok := reader.FlushPending(); ok {
		t.Errorf("FlushPending after scan error must report false, got (%+v, %v)", evt, ok)
	}
}

func TestStreamReader_FlushPending_UnterminatedFrameWithStickyState(t *testing.T) {
	t.Parallel()

	const wire = "id: 1\nretry: 2500\ndata: first\n\nid: 2\nevent: tail\ndata: line1\ndata: line2\n"

	reader := sseparse.NewStreamReader(strings.NewReader(wire))

	first, err := reader.Next()
	if err != nil {
		t.Fatalf("first Next: %v", err)
	}

	if first.ID != "1" || first.Data() != "first" || first.Retry != 2500 {
		t.Errorf("unexpected first event: %+v", first)
	}

	if evt, ok := reader.FlushPending(); ok {
		t.Fatalf("FlushPending before EOF must report false, got (%+v, %v)", evt, ok)
	}

	if _, err := reader.Next(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF after first event, got %v", err)
	}

	pending, ok := reader.FlushPending()
	if !ok {
		t.Fatal("expected FlushPending to return the unterminated final frame")
	}

	if pending.Type != "tail" || pending.ID != "2" || pending.Retry != 2500 {
		t.Errorf("pending metadata mismatch: %+v", pending)
	}

	if pending.Data() != "line1\nline2" {
		t.Errorf("pending data: got %q, want %q", pending.Data(), "line1\nline2")
	}

	if evt, ok := reader.FlushPending(); ok {
		t.Errorf("second FlushPending must be one-shot false, got (%+v, %v)", evt, ok)
	}
}

func TestStreamReader_FlushPending_NoPendingFrames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		wire string
	}{
		{name: "ends_on_blank_line", wire: "data: complete\n\n"},
		{name: "comments_and_id_retry_without_data", wire: ": keepalive\nid: 9\nretry: 1000\n"},
		{name: "empty_stream", wire: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			reader := sseparse.NewStreamReader(strings.NewReader(tc.wire))

			for {
				_, err := reader.Next()
				if errors.Is(err, io.EOF) {
					break
				}

				if err != nil {
					t.Fatalf("unexpected Next error: %v", err)
				}
			}

			if evt, ok := reader.FlushPending(); ok {
				t.Errorf("expected no pending frame, got (%+v, %v)", evt, ok)
			}
		})
	}
}
