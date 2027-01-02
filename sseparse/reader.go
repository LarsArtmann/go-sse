package sseparse

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	// DefaultMaxLineBytes is the default cap on a single SSE wire line. Lines
	// longer than the cap fail the scan with an error wrapping
	// bufio.ErrTooLong (matchable via errors.Is). Override it per call with
	// [WithMaxLineBytes].
	DefaultMaxLineBytes = 1024 * 1024 // 1 MiB max single line
	initialLineCap      = 64 * 1024   // 64 KiB initial buffer
)

// utf8BOM is the UTF-8 byte-order mark (U+FEFF). The SSE spec decodes the
// stream with UTF-8 decode, which strips exactly one leading BOM.
var utf8BOM = [...]byte{0xEF, 0xBB, 0xBF} //nolint:gochecknoglobals // byte arrays cannot be const

// ReadOption customizes how a reader scans the SSE wire format. Options are
// accepted as trailing variadic arguments by [ReadEvents], [ReadNEvents], and
// [NewStreamReader]; they compose left to right.
type ReadOption func(*readConfig)

// readConfig accumulates the applied [ReadOption]s for one read.
type readConfig struct {
	maxLineBytes int
}

// applyReadOptions folds opts into a config, starting from the defaults.
func applyReadOptions(opts []ReadOption) readConfig {
	cfg := readConfig{maxLineBytes: DefaultMaxLineBytes}

	for _, opt := range opts {
		opt(&cfg)
	}

	return cfg
}

// WithMaxLineBytes sets the cap on a single SSE wire line (including its
// terminator), overriding [DefaultMaxLineBytes]. A non-positive value is
// ignored and keeps the default. For framing parsers that treat the size axis
// as first-class (e.g. bounded protocol parsers), mirror your own limit here
// so the reader rejects the same inputs your parser would.
func WithMaxLineBytes(maxBytes int) ReadOption {
	return func(cfg *readConfig) {
		if maxBytes > 0 {
			cfg.maxLineBytes = maxBytes
		}
	}
}

// ReadEvents parses the SSE wire format from r and returns all decoded events.
// It reads until EOF, so the source must close or end the stream (e.g., an HTTP
// response body from a handler that sends all events and returns).
//
// The parser implements the WHATWG HTML Living Standard § 9.2.6 event-stream
// interpretation (conformance is pinned by the Web Platform Tests vectors in
// the corpus consumed by wpt_format_corpus_test.go):
//
//   - Lines end with CR, LF, or CRLF (§ 9.2.5 end-of-line).
//   - Exactly one leading UTF-8 BOM is stripped; a mid-stream BOM is data.
//   - Field names are case-sensitive; unknown fields and ":" comments are ignored.
//   - A single leading space after the ":" separator is stripped (never a tab).
//   - Only frames with at least one data: line dispatch; a "data:" line with an
//     empty value still dispatches an event with an empty payload.
//   - The last event ID is sticky: an id: field updates the buffer, the buffer
//     persists across frames, and each dispatched event reports the buffer's
//     value at dispatch time. An id: value containing U+0000 NULL is ignored.
//   - The retry: value must be all ASCII digits (leading zeros allowed); an
//     invalid value is ignored without resetting a previous one. Like the last
//     event ID, the reconnection time is connection-level state: it persists
//     across frames, and each dispatched event reports the value in effect.
//   - An incomplete final frame (no blank line before EOF) is discarded, per
//     "Once the end of the file is reached, any pending data must be discarded".
//     [StreamReader.FlushPending] surfaces such a frame on demand.
//
// A line whose bytes plus terminator no longer fit within
// [DefaultMaxLineBytes] (1 MiB) fails the scan: the returned error wraps
// bufio.ErrTooLong (and the underlying cause), matchable via errors.Is. Use
// [WithMaxLineBytes] to change the cap.
//
// Individual data: lines are preserved in [Event.DataLines] with their values
// only (no "data: " prefix); use [Event.Data] for the rejoined payload.
func ReadEvents(r io.Reader, opts ...ReadOption) ([]Event, error) {
	parser := streamParser{} //nolint:exhaustruct_v5 // zero value is the initial parser state
	scanner := newSSEScanner(r, applyReadOptions(opts).maxLineBytes)

	for scanner.Scan() {
		parser.acceptLine(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan SSE stream: %w", err)
	}

	return parser.events, nil
}

// ReadNEvents reads up to count events from r. Returns as soon as count events
// have been dispatched, without waiting for EOF. This is the streaming-reader
// counterpart to [ReadEvents]: use it with a live SSE connection body that
// does not close on its own (e.g., a handler broadcasting through a
// Broadcaster).
//
// Wire-format semantics are identical to [ReadEvents] (spec § 9.2.6), except
// that reading stops early: a frame still pending when count is reached is
// naturally discarded, as is a frame pending at EOF.
//
// A scanner error after events have been collected is treated as a clean
// connection close, not a failure.
//
// Note: ReadNEvents creates a new [bufio.Scanner] per call. If the underlying
// reader has buffered more data than the returned events, that data is lost
// when the scanner is discarded. For repeated reads on the same live stream
// (e.g., read event, trigger action, read next event), use [StreamReader] to
// keep a single scanner across calls.
func ReadNEvents(r io.Reader, count int, opts ...ReadOption) ([]Event, error) {
	if count <= 0 {
		return nil, nil
	}

	parser := streamParser{} //nolint:exhaustruct_v5 // zero value is the initial parser state
	scanner := newSSEScanner(r, applyReadOptions(opts).maxLineBytes)

	for scanner.Scan() {
		parser.acceptLine(scanner.Text())

		if len(parser.events) >= count {
			return parser.events, nil
		}
	}

	if err := scanner.Err(); err != nil {
		if len(parser.events) > 0 {
			return parser.events, nil
		}

		return nil, fmt.Errorf("scan SSE stream: %w", err)
	}

	return parser.events, nil
}

// StreamReader reads SSE events from a live stream one at a time. It wraps a
// single [bufio.Scanner], so it can be called repeatedly on the same
// connection without losing buffered data — the key advantage over calling
// [ReadNEvents] multiple times, where each call creates and discards a new
// scanner.
//
// Use [NewStreamReader] to create a reader, then call [StreamReader.Next] for
// each event (the assert package's MustReadNextEvent wraps it for tests). When
// the stream ends, [StreamReader.FlushPending] surfaces a final frame the
// spec would otherwise discard. The reader is not safe for concurrent use;
// use it from a single goroutine.
type StreamReader struct {
	parser  streamParser
	scanner *bufio.Scanner
	sent    int
	eof     bool // set once the scanner reports a clean EOF
}

// NewStreamReader creates a [StreamReader] that parses the SSE wire format
// from r. Wire-format semantics are identical to [ReadEvents] (spec § 9.2.6).
func NewStreamReader(r io.Reader, opts ...ReadOption) *StreamReader {
	return &StreamReader{ //nolint:exhaustruct_v5 // scanner/parser zero values are correct
		scanner: newSSEScanner(r, applyReadOptions(opts).maxLineBytes),
	}
}

// Next reads and returns the next event from the stream. It blocks until an
// event is dispatched, the stream ends (io.EOF), or a scan error occurs.
// Wire-format semantics are identical to [ReadEvents] (spec § 9.2.6).
func (sr *StreamReader) Next() (Event, error) {
	for sr.sent >= len(sr.parser.events) {
		if !sr.scanner.Scan() {
			if err := sr.scanner.Err(); err != nil {
				return Event{}, fmt.Errorf("scan SSE stream: %w", err)
			}

			sr.eof = true

			return Event{}, io.EOF
		}

		sr.parser.acceptLine(sr.scanner.Text())
	}

	evt := sr.parser.events[sr.sent]
	sr.sent++

	return evt, nil
}

// FlushPending returns the frame the parser was still holding when the stream
// ended without a terminating blank line. WHATWG § 9.2.6 discards such a
// pending frame ("Once the end of the file is reached, any pending data must
// be discarded"), and [Next] therefore reports io.EOF without dispatching it;
// this method surfaces it for consumers that must account for those bytes
// anyway (e.g. metering a stream whose server skips the final blank line).
//
// It reports false when nothing is pending: the stream ended on a blank line,
// the pending frame carried no data: line (comments or id:/retry: fields
// only), the scanner ended with an error rather than a clean EOF, or the
// frame was already flushed (the flush is one-shot). Call it only after [Next]
// returned io.EOF; mid-stream it reports false, so a stream still delivering
// lines is never truncated early. The returned event carries the sticky
// id:/retry: state in effect at EOF, exactly as a dispatched frame would.
func (sr *StreamReader) FlushPending() (Event, bool) {
	if !sr.eof || len(sr.parser.frame.DataLines) == 0 {
		return Event{}, false
	}

	evt := sr.parser.frame
	evt.ID = sr.parser.lastID
	evt.Retry = sr.parser.retry
	sr.parser.frame = Event{}

	return evt, true
}

// streamParser holds the spec-mandated parsing state of one event stream.
//
// It separates per-frame state (the event type and data lines under
// construction, reset at every blank line) from connection-level state: the
// last event ID buffer and the reconnection time, which persist across frames
// until the next id:/retry: field. Each dispatched event snapshots the
// connection-level state, exactly as browsers attach lastEventId and the
// reconnection time to dispatched MessageEvents.
type streamParser struct {
	events []Event
	frame  Event // per-frame accumulator: Type and DataLines only

	// Raw wire ID: branding belongs at the sse transport boundary (zero-dep module).
	// Internal sticky state mirroring Event.ID's raw-string contract; the
	// suppression exists so the strong-id rule does not flag the parser's
	// own bookkeeping. Not part of any public API.
	//branching-flow:ignore strong-id
	lastID string // sticky last event ID buffer (spec § 9.2.6)
	retry  uint   // sticky reconnection time in milliseconds
}

// acceptLine feeds one wire line (terminator stripped) into the parser. An
// empty line dispatches the frame under construction.
func (p *streamParser) acceptLine(line string) {
	if line == "" {
		p.dispatchFrame()

		return
	}

	p.applyField(line)
}

// dispatchFrame appends the frame to the events if it carries data lines, then
// resets the per-frame accumulator. Frames without data (comments, id/retry-only
// frames) never dispatch, matching browser behavior — but their id:/retry:
// fields have already updated the sticky buffers, so they still take effect on
// the next dispatched event.
func (p *streamParser) dispatchFrame() {
	if len(p.frame.DataLines) > 0 {
		p.frame.ID = p.lastID
		p.frame.Retry = p.retry
		p.events = append(p.events, p.frame)
	}

	p.frame = Event{}
}

// applyField parses a single SSE wire line and folds it into the parser state.
func (p *streamParser) applyField(line string) {
	if strings.HasPrefix(line, ":") {
		return // SSE comment, ignore
	}

	field, value := parseSSEField(line)

	switch field {
	case "event":
		p.frame.Type = value
	case "data":
		p.frame.DataLines = append(p.frame.DataLines, value)
	case "id":
		// Spec § 9.2.6: "If the field value does not contain U+0000 NULL, then
		// set the last event ID buffer to the field value. Otherwise, ignore
		// the field." An empty value resets the buffer to "".
		if !strings.ContainsRune(value, '\x00') {
			p.lastID = value
		}
	case "retry":
		// Spec § 9.2.6: only an all-ASCII-digit value (leading zeros allowed)
		// updates the reconnection time; anything else is ignored without
		// resetting a previously set value. 64-bit width so full millisecond
		// ranges parse on every platform.
		if ms, err := strconv.ParseUint(value, 10, 64); err == nil {
			p.retry = uint(ms)
		}
	}
}

// newSSEScanner creates a bufio.Scanner for SSE wire-format parsing: lines are
// split on CR, LF, or CRLF, and a single leading UTF-8 BOM is stripped. The
// initial buffer capacity never exceeds the line cap, so bufio enforces
// exactly maxLineBytes.
func newSSEScanner(r io.Reader, maxLineBytes int) *bufio.Scanner {
	scanner := bufio.NewScanner(stripLeadingBOM(r))
	scanner.Buffer(make([]byte, 0, min(initialLineCap, maxLineBytes)), maxLineBytes)
	scanner.Split(splitSSELines)

	return scanner
}

// parseSSEField splits an SSE line into field name and value. Per the SSE spec,
// the value is everything after the first colon, with a single leading space
// stripped if present. Lines without a colon produce the full line as the field
// with an empty value.
func parseSSEField(line string) (string, string) {
	field, value, found := strings.Cut(line, ":")
	if !found {
		return line, ""
	}

	return field, strings.TrimPrefix(value, " ")
}
