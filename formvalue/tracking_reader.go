package main

import (
	"io"
	"sync/atomic"
)

// countingBody wraps an io.ReadCloser to record how many bytes a handler
// actually reads from r.Body.
type countingBody struct {
	rc    io.ReadCloser
	bytes atomic.Int64
}

func (c *countingBody) Read(p []byte) (int, error) {
	n, err := c.rc.Read(p)
	c.bytes.Add(int64(n))
	return n, err
}

func (c *countingBody) Close() error {
	return c.rc.Close()
}

func (c *countingBody) BytesRead() int64 {
	return c.bytes.Load()
}
