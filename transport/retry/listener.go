package retry

import (
	"net"
	"time"
)

// Listener wraps a net.Listener and retries on Accept errors based on the
// configured callbacks. By default, it retries only on temporary errors.
//
// It is particularly useful for client-side reverse connection setups to prevent
// infinite 100% CPU hot-loops in the reconnect delegate when transient accept
// errors (such as file descriptor exhaustion) occur. It can also be used by
// regular servers that need to gracefully tolerate temporary OS errors.
type Listener struct {
	net.Listener
	options Options
}

// NewListener creates a new retrying Listener.
func NewListener(listener net.Listener, opts ...SetOption) *Listener {
	o := DefaultOptions()
	Apply(&o, opts...)
	return &Listener{
		Listener: listener,
		options:  o,
	}
}

// Accept accepts the next connection, retrying on errors based on the
// configured callbacks.
func (l *Listener) Accept() (net.Conn, error) {
	attempt := 0
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			attempt++

			// Handle error callback
			if l.options.OnError != nil {
				if !l.options.OnError(err) {
					return nil, err
				}
			} else {
				// Default behavior: stop on non-temporary errors
				if ne, ok := err.(interface{ Temporary() bool }); !ok || !ne.Temporary() {
					return nil, err
				}
			}

			// Determine backoff delay
			if l.options.Backoff != nil {
				if delay := l.options.Backoff(err, attempt); delay > 0 {
					time.Sleep(delay)
				}
			}
			continue
		}
		return conn, nil
	}
}
