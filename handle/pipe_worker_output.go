package handle

import (
	"sync"
)

const maxSyncBufferBytes = 64 * 1024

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
	buf []byte
}

// Write satisfies io.Writer so syncBuffer can be assigned to cmd.Stdout/Stderr.
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	if len(p) >= maxSyncBufferBytes {
		b.buf = append(b.buf[:0], p[len(p)-maxSyncBufferBytes:]...)
		return n, nil
	}
	if excess := len(b.buf) + len(p) - maxSyncBufferBytes; excess > 0 {
		copy(b.buf, b.buf[excess:])
		b.buf = b.buf[:len(b.buf)-excess]
	}
	b.buf = append(b.buf, p...)
	return n, nil
}

// String returns the bounded output tail captured so far.
func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.buf)
}
