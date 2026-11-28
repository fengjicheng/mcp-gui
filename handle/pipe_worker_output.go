package handle

import (
	"strings"
	"sync"
)

// syncBuffer is a concurrency-safe accumulator for pipe worker stdout/stderr.
//
// os/exec writes to cmd.Stdout/cmd.Stderr from an internal copy goroutine while
// the child process is alive. For persistent workers the manager reads the
// captured output (via String) from callLocked/shutdown/kill on other
// goroutines while that copy is still in flight, so a plain strings.Builder —
// which does not support concurrent Write/Read — is a data race. syncBuffer
// serializes both sides under a mutex.
type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

// Write satisfies io.Writer so syncBuffer can be assigned to cmd.Stdout/Stderr.
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String returns the accumulated output captured so far.
func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
