package retry

import (
	"errors"
	"net"
	"testing"
	"time"
)

type mockListener struct {
	net.Listener
	acceptFunc func() (net.Conn, error)
}

func (m *mockListener) Accept() (net.Conn, error) {
	return m.acceptFunc()
}

type tempNetError struct {
	error
}

func (e tempNetError) Temporary() bool {
	return true
}

func TestListener(t *testing.T) {
	t.Run("success accept", func(t *testing.T) {
		c1, c2 := net.Pipe()
		defer c1.Close()
		defer c2.Close()

		ml := &mockListener{
			acceptFunc: func() (net.Conn, error) {
				return c1, nil
			},
		}

		rl := NewListener(ml)
		conn, err := rl.Accept()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn != c1 {
			t.Errorf("expected returned connection to be c1")
		}
	})

	t.Run("retry temporary error with custom backoff", func(t *testing.T) {
		c1, c2 := net.Pipe()
		defer c1.Close()
		defer c2.Close()

		calls := 0
		ml := &mockListener{
			acceptFunc: func() (net.Conn, error) {
				calls++
				if calls == 1 {
					return nil, tempNetError{error: errors.New("temp error")}
				}
				return c1, nil
			},
		}

		backoffCalled := false
		rl := NewListener(ml,
			WithBackoff(func(err error, attempt int) time.Duration {
				if attempt != 1 {
					t.Errorf("expected attempt 1, got %d", attempt)
				}
				backoffCalled = true
				return 1 * time.Millisecond
			}),
		)

		conn, err := rl.Accept()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if conn != c1 {
			t.Errorf("expected returned connection to be c1")
		}
		if !backoffCalled {
			t.Errorf("expected backoff strategy to be called")
		}
	})

	t.Run("abort on error callback returning false", func(t *testing.T) {
		expectedErr := errors.New("fatal error")
		ml := &mockListener{
			acceptFunc: func() (net.Conn, error) {
				return nil, expectedErr
			},
		}

		onErrorCalled := false
		rl := NewListener(ml,
			WithOnError(func(err error) bool {
				onErrorCalled = true
				if err != expectedErr {
					t.Errorf("unexpected error passed to callback: %v", err)
				}
				return false // abort
			}),
		)

		_, err := rl.Accept()
		if err != expectedErr {
			t.Errorf("expected error %v, got %v", expectedErr, err)
		}
		if !onErrorCalled {
			t.Errorf("expected OnError callback to be called")
		}
	})
}
