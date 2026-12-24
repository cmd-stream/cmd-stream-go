package cln

import (
	"net"
)

// ListenerConnFactory wraps a net.Listener to act as a client.ConnFactory.
//
// Note: In client-side reverse connection setups, the client's reconnect delegate
// invokes ConnFactory.New() inside an infinite retry loop. If the listener's
// Accept() call returns transient errors (e.g. file descriptor exhaustion),
// it can cause a 100% CPU hot-loop. To prevent this, wrap the listener using
// the `retry` package (e.g. `retry.NewListener`) before passing it here.
type ListenerConnFactory struct {
	listener net.Listener
}

// NewListenerConnFactory creates a new ListenerConnFactory.
func NewListenerConnFactory(listener net.Listener) *ListenerConnFactory {
	return &ListenerConnFactory{
		listener: listener,
	}
}

// New accepts the next connection.
func (f *ListenerConnFactory) New() (net.Conn, error) {
	return f.listener.Accept()
}
