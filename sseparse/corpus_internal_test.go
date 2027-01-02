package sseparse

import (
	"strings"
	"testing"
)

// corruptCorpusForTest swaps the embedded corpus bytes for garbage and
// restores them on cleanup. Deliberately not parallel: corpusJSON is package
// state, and the parked parallel conformance tests must not observe the
// mutation (sequential tests finish before parallel ones resume).
func corruptCorpusForTest(t *testing.T) {
	t.Helper()

	original := corpusJSON
	corpusJSON = []byte("{not json")
	t.Cleanup(func() { corpusJSON = original })
}

//nolint:paralleltest // mutates corpusJSON; parallel corpus readers must not observe it
func TestCorpus_DecodeFailure(t *testing.T) {
	corruptCorpusForTest(t)

	vectors, err := Corpus()
	if err == nil {
		t.Fatalf("Corpus() succeeded on corrupt JSON: %d vectors", len(vectors))
	}

	if !strings.Contains(err.Error(), "decode embedded WPT format corpus") {
		t.Errorf("error should name the corpus decode, got: %v", err)
	}
}
