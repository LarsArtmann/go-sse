// Package assert holds the testing.TB-taking helpers around the
// [github.com/larsartmann/go-sse/sseparse] parser: the Require* assertions on
// decoded events and the Must* fatal wrappers around the read functions and
// the conformance corpus.
//
// It is a separate package, not part of package sseparse, so production
// consumers of the parser ([sseparse.ReadEvents], [sseparse.ReadNEvents],
// [sseparse.StreamReader], [sseparse.Corpus]) do not link `testing` into
// their binaries: package sseparse imports no testing anywhere (pinned by
// TestPackageSurfaceStaysTestingFree in the sseparse module), and every
// helper here takes testing.TB, so an import of this package is a test-only
// import by construction. Consumers reach these helpers either by importing
// this package directly or through the ssetest re-exports, which delegate
// here.
//
// All helpers accept [testing.TB] rather than *testing.T, so they work with
// *testing.T, *testing.B, and Ginkgo's GinkgoT().
package assert
