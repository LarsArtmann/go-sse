// Package sseparse is the zero-dependency SSE wire-format parser behind
// [github.com/larsartmann/go-sse/ssetest]: it implements the WHATWG HTML
// Living Standard § 9.2.6 event-stream interpretation and exports the WPT
// conformance corpus as consumable data.
//
// It exists as its own Go module with no third-party requires, so parsers and
// non-HTTP consumers (unix-socket daemons, protocol libraries, spec oracles)
// can adopt it without pulling go-sse, go-branded-id, or go-error-family into
// their module graph. The HTTP collection helpers ([ssetest.Collect] and
// friends) live one module up in ssetest, which re-exports this package's API
// for backward compatibility.
//
// The parser surface imports no `testing`, so production consumers do not
// link the test framework into their binaries. The testing.TB-taking helpers
// (the Must* wrappers and Require* assertions) live in the sibling
// [github.com/larsartmann/go-sse/sseparse/assert] package; ssetest
// re-exports both for consumers who want a single import.
//
// # Quick start
//
//	events, err := sseparse.ReadEvents(r)
//	if err != nil {
//	    t.Fatal(err)
//	}
//	assert.RequireData(t, events[0], "hello")
//
// # Spec oracle for another parser
//
// The transcribed WPT format corpus is exported as data via [Corpus]: run your
// own parser over each vector's Wire and compare the dispatched events to the
// vector's Events — the exact vectors that pin this package's own parser, with
// no sseparse parsing code in the loop:
//
//	for _, vector := range assert.MustCorpus(t) {
//	    got := myParser(vector.Wire)
//	    requireEqual(t, vector.Events, got)
//	}
package sseparse
