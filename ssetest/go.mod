module github.com/larsartmann/go-sse/ssetest

go 1.27

require (
	github.com/larsartmann/go-sse v0.7.0
	github.com/larsartmann/go-sse/sseparse v0.2.1
)

replace github.com/larsartmann/go-sse/sseparse => ../sseparse

require (
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	github.com/larsartmann/go-error-family v0.12.0 // indirect
)
