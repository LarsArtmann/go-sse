package assert

import (
	"io"
	"testing"

	"github.com/larsartmann/go-sse/sseparse"
)

// must returns v, failing the test through tb when err is non-nil. The Must*
// helpers share it so the failure branch has package-local test coverage: the
// wrapped sseparse calls have no injectable failure ([sseparse.Corpus] decodes
// compile-time-embedded bytes).
func must[T any](tb testing.TB, v T, err error, format string, args ...any) T {
	tb.Helper()

	if err != nil {
		tb.Fatalf(format, append(args, err)...)
	}

	return v
}

// MustReadEvents is like [sseparse.ReadEvents] but calls t.Fatal on error.
// Accepts [testing.TB], so it works with *testing.T, *testing.B, and
// GinkgoT().
func MustReadEvents(tb testing.TB, r io.Reader, opts ...sseparse.ReadOption) []sseparse.Event {
	tb.Helper()

	return must(tb, sseparse.ReadEvents(r, opts...), "read SSE events: %v")
}

// MustReadNEvents is like [sseparse.ReadNEvents] but calls t.Fatal on error.
// Use this with streaming SSE connections that do not close on their own.
// Accepts [testing.TB], so it works with *testing.T, *testing.B, and
// GinkgoT().
//
// For repeated reads on the same live stream, prefer [sseparse.StreamReader] +
// [MustReadNextEvent] to avoid losing buffered data between calls.
func MustReadNEvents(tb testing.TB, r io.Reader, count int, opts ...sseparse.ReadOption) []sseparse.Event {
	tb.Helper()

	return must(tb, sseparse.ReadNEvents(r, count, opts...), "read %d SSE events: %v", count)
}

// MustReadNextEvent reads the next event from sr and calls tb.Fatal on error.
// Accepts [testing.TB], so it works with *testing.T, *testing.B, and
// GinkgoT().
func MustReadNextEvent(tb testing.TB, sr *sseparse.StreamReader) sseparse.Event {
	tb.Helper()

	return must(tb, sr.Next(), "read SSE event: %v")
}

// MustCorpus is like [sseparse.Corpus] but calls tb.Fatal on error. Accepts
// [testing.TB], so it works with *testing.T, *testing.B, and GinkgoT(). The
// embedded corpus is fixed at compile time, so in practice this never fails;
// it fails only if the checked-in JSON is corrupt, which CI catches.
func MustCorpus(tb testing.TB) []sseparse.ConformanceVector {
	tb.Helper()

	return must(tb, sseparse.Corpus(), "load WPT format corpus: %v")
}
