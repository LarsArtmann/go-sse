package assert

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/larsartmann/go-sse/sseparse"
)

// recordingTB captures Fatal/Errorf calls instead of failing the test run.
// It satisfies testing.TB by embedding the interface; methods the Require*
// helpers do not call are never reached. All helpers accept testing.TB, so
// this also proves Ginkgo's GinkgoT() and *testing.B work with them.
type recordingTB struct {
	testing.TB

	fatals []string
	errors []string
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Fatal(args ...any) {
	r.fatals = append(r.fatals, fmt.Sprint(args...))
}

func (r *recordingTB) Fatalf(format string, args ...any) {
	r.fatals = append(r.fatals, fmt.Sprintf(format, args...))
}

func (r *recordingTB) Error(args ...any) {
	r.errors = append(r.errors, fmt.Sprint(args...))
}

func (r *recordingTB) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func TestRequireEventCount_Failure(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	RequireEventCount(tb, nil, 2)

	if len(tb.fatals) != 1 || !strings.Contains(tb.fatals[0], "got 0, want 2") {
		t.Errorf("expected count mismatch fatal; got %v", tb.fatals)
	}
}

func TestRequireEventType_Failure(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	RequireEventType(tb, sseparse.Event{Type: "feed"}, "alert")

	if len(tb.fatals) != 1 || !strings.Contains(tb.fatals[0], `"alert"`) {
		t.Errorf("expected type mismatch fatal; got %v", tb.fatals)
	}
}

func TestRequireData_Failure(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	RequireData(tb, sseparse.Event{DataLines: []string{"a"}}, "b")

	if len(tb.errors) != 1 || !strings.Contains(tb.errors[0], "data") {
		t.Errorf("expected data mismatch error; got %v", tb.errors)
	}
}

func TestRequireDataContains_Failure(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	RequireDataContains(tb, sseparse.Event{DataLines: []string{"hello"}}, "goodbye")

	if len(tb.errors) != 1 || !strings.Contains(tb.errors[0], "goodbye") {
		t.Errorf("expected substring error; got %v", tb.errors)
	}
}

func TestRequireEventID_Failure(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	RequireEventID(tb, sseparse.Event{ID: "41"}, "42")

	if len(tb.fatals) != 1 || !strings.Contains(tb.fatals[0], `"41"`) {
		t.Errorf("expected ID mismatch fatal; got %v", tb.fatals)
	}
}

func TestRequireRetry_Failure(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	RequireRetry(tb, sseparse.Event{Retry: 1000}, 3000)

	if len(tb.fatals) != 1 || !strings.Contains(tb.fatals[0], "1000") {
		t.Errorf("expected retry mismatch fatal; got %v", tb.fatals)
	}
}

// progressSignal is the typed want for the RequireDataJSON tests.
type progressSignal struct {
	Progress float64 `json:"progress"`
	Name     string  `json:"name"`
}

func TestRequireDataJSON_TypedWant(t *testing.T) {
	t.Parallel()

	evt := sseparse.Event{DataLines: []string{`{"progress":50,"name":"upload"}`}}
	RequireDataJSON(t, evt, progressSignal{Progress: 50, Name: "upload"})
}

func TestRequireDataJSON_MapWant(t *testing.T) {
	t.Parallel()

	evt := sseparse.Event{DataLines: []string{`{"progress":50}`}}
	RequireDataJSON(t, evt, map[string]any{"progress": 50.0})
}

func TestRequireDataJSON_KeyOrderAndWhitespaceDoNotMatter(t *testing.T) {
	t.Parallel()

	evt := sseparse.Event{DataLines: []string{`{ "name" : "upload" ,  "progress":50 }`}}
	RequireDataJSON(t, evt, progressSignal{Progress: 50, Name: "upload"})
}

func TestRequireDataJSON_MismatchFails(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	evt := sseparse.Event{DataLines: []string{`{"progress":40}`}}
	RequireDataJSON(tb, evt, map[string]any{"progress": 50.0})

	if len(tb.errors) != 1 {
		t.Fatalf("expected 1 error, got %v", tb.errors)
	}
}

func TestRequireDataJSON_InvalidJSONFailsFatally(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	evt := sseparse.Event{DataLines: []string{`{not json`}}
	RequireDataJSON(tb, evt, map[string]any{})

	if len(tb.fatals) != 1 || !strings.Contains(tb.fatals[0], "{not json") {
		t.Fatalf("expected fatal naming the payload; got %v", tb.fatals)
	}
}

func TestRequireDataJSON_AcceptsTestingB(t *testing.T) {
	t.Parallel()

	b := &testing.B{}
	RequireDataJSON(b, sseparse.Event{DataLines: []string{`"x"`}}, "x")
}

// TestHelpers_AcceptTestingB proves the helpers work with *testing.B, not just
// *testing.T — the reason every public helper takes testing.TB.
func TestHelpers_AcceptTestingB(t *testing.T) {
	t.Parallel()

	b := &testing.B{}
	RequireEventCount(b, []sseparse.Event{{Type: "x"}}, 1)
	RequireEventType(b, sseparse.Event{Type: "x"}, "x")
	RequireEventID(b, sseparse.Event{ID: "1"}, "1")
	RequireRetry(b, sseparse.Event{}, 0)
	RequireData(b, sseparse.Event{DataLines: []string{"x"}}, "x")
	RequireDataContains(b, sseparse.Event{DataLines: []string{"x"}}, "x")

	if b.Failed() {
		t.Error("helper calls on *testing.B should not fail")
	}
}

// TestMust_FatalsOnError covers the shared failure branch behind every Must*
// helper directly: the wrapped sseparse calls have no injectable failure.
func TestMust_FatalsOnError(t *testing.T) {
	t.Parallel()

	tb := &recordingTB{}
	got := must(tb, func() (int, error) {
		return 7, errors.New("boom")
	}, "wrapped: %v")

	if got != 0 {
		t.Errorf("must returned %d after a fatal, want the zero value", got)
	}

	if len(tb.fatals) != 1 || !strings.Contains(tb.fatals[0], "wrapped: boom") {
		t.Errorf("expected wrapped fatal; got %v", tb.fatals)
	}

	tbWithArgs := &recordingTB{}
	must(tbWithArgs, func() (int, error) {
		return 7, errors.New("boom")
	}, "count %d: %v", 3)

	if len(tbWithArgs.fatals) != 1 || !strings.Contains(tbWithArgs.fatals[0], "count 3: boom") {
		t.Errorf("expected formatted fatal with args; got %v", tbWithArgs.fatals)
	}
}

func TestMust_ReturnsValueOnSuccess(t *testing.T) {
	t.Parallel()

	got := must(t, func() (int, error) {
		return 7, nil
	}, "never: %v")
	if got != 7 {
		t.Errorf("must returned %d, want 7", got)
	}
}
