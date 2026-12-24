package cln

import (
	"net"
	"testing"
)

type mockListener struct {
	net.Listener
	acceptFunc func() (net.Conn, error)
}

func (m *mockListener) Accept() (net.Conn, error) {
	return m.acceptFunc()
}

func TestListenerConnFactory(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	ml := &mockListener{
		acceptFunc: func() (net.Conn, error) {
			return c1, nil
		},
	}

	factory := NewListenerConnFactory(ml)
	conn, err := factory.New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if conn != c1 {
		t.Errorf("expected returned connection to be c1")
	}
}
