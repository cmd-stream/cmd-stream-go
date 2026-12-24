package srv

import (
	"errors"
	"net"
	"os"
	"sync"
	"time"
)

// DialedListener wraps dialed TCP connections to act as a core.Listener.
// This allows the Server to accept connections that it initiated (dialed)
// rather than connections initiated by the client.
type DialedListener struct {
	conns    chan net.Conn
	done     chan struct{}
	closed   bool
	deadline time.Time
	mu       sync.Mutex
	wg       sync.WaitGroup
}

// NewDialedListener creates a new DialedListener.
func NewDialedListener(capacity int) *DialedListener {
	return &DialedListener{
		conns: make(chan net.Conn, capacity),
		done:  make(chan struct{}),
	}
}

// Add enqueues an established connection.
func (l *DialedListener) Add(conn net.Conn) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		_ = conn.Close()
		return
	}
	l.wg.Add(1)
	l.mu.Unlock()

	defer l.wg.Done()

	select {
	case l.conns <- conn:
	case <-l.done:
		_ = conn.Close()
	}
}

// Accept retrieves the next connection.
func (l *DialedListener) Accept() (net.Conn, error) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil, errors.New("listener closed")
	}
	deadline := l.deadline
	l.mu.Unlock()

	var timeout <-chan time.Time
	if !deadline.IsZero() {
		duration := time.Until(deadline)
		if duration <= 0 {
			return nil, os.ErrDeadlineExceeded
		}
		timer := time.NewTimer(duration)
		defer timer.Stop()
		timeout = timer.C
	}

	select {
	case conn, ok := <-l.conns:
		if !ok {
			return nil, errors.New("listener closed")
		}
		return conn, nil
	case <-l.done:
		return nil, errors.New("listener closed")
	case <-timeout:
		return nil, os.ErrDeadlineExceeded
	}
}

// Addr returns a dummy network address.
func (l *DialedListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4zero, Port: 0}
}

// SetDeadline sets the deadline for Accept calls.
func (l *DialedListener) SetDeadline(t time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.deadline = t
	return nil
}

// Close closes the listener.
func (l *DialedListener) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil
	}
	l.closed = true
	close(l.done)
	l.mu.Unlock()

	l.wg.Wait()

	close(l.conns)
	for conn := range l.conns {
		_ = conn.Close()
	}
	return nil
}
