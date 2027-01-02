package assert

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-sse/sseparse"
)

// errTestReadFailure and failingReader mirror the reader_test.go fixtures of
// the sseparse package: a reader whose Read always fails, so the Must*
// helpers' error paths are reachable.
var errTestReadFailure = errTestFailure{}

type errTestFailure struct{}

func (errTestFailure) Error() string { return "test: simulated read failure" }

type failingReader struct{}

func (failingReader) Read(p []byte) (int, error) {
	return 0, errTestReadFailure
}

func TestMustReadEvents(t *testing.T) {
	t.Parallel()

	const wire = "event: feed\ndata: hello\n\n"

	events := MustReadEvents(t, strings.NewReader(wire))
	RequireEventCount(t, events, 1)
}

func TestMustReadEvents_FailingReader(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	MustReadEvents(tb, failingReader{})

	if len(tb.fatals) != 1 {
		t.Errorf("expected fatal from failing reader; got %v", tb.fatals)
	}
}

func TestMustReadNEvents(t *testing.T) {
	t.Parallel()

	const wire = "data: 1\n\ndata: 2\n\n"

	events := MustReadNEvents(t, strings.NewReader(wire), 2)
	RequireEventCount(t, events, 2)

	tb := &recordingTB{}
	MustReadNEvents(tb, failingReader{}, 2)

	if len(tb.fatals) != 1 {
		t.Errorf("expected fatal from failing reader; got %v", tb.fatals)
	}
}

func TestMustReadNextEvent(t *testing.T) {
	t.Parallel()

	reader := sseparse.NewStreamReader(strings.NewReader("event: ping\ndata: pong\n\n"))

	evt := MustReadNextEvent(t, reader)
	if evt.Type != "ping" {
		t.Errorf("type: got %q, want %q", evt.Type, "ping")
	}

	if evt.Data() != "pong" {
		t.Errorf("data: got %q, want %q", evt.Data(), "pong")
	}
}

// TestMustReadNextEvent_Failure pins the must-helper's fatal path: a failing
// reader surfaces as a tb.Fatalf (via recordingTB, which also proves the
// helper works with any testing.TB, not just *testing.T).
func TestMustReadNextEvent_Failure(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}

	evt := MustReadNextEvent(tb, sseparse.NewStreamReader(failingReader{}))

	if len(tb.fatals) != 1 || !strings.Contains(tb.fatals[0], "read SSE event") {
		t.Errorf("expected read-failure fatal; got %v (event %+v)", tb.fatals, evt)
	}
}

func TestMustCorpus(t *testing.T) {
	t.Parallel()

	vectors := MustCorpus(t)

	if len(vectors) == 0 {
		t.Fatal("MustCorpus returned no vectors")
	}
}
