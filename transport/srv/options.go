package srv

import (
	"time"
)

// ReverseDialerOptions defines the configuration settings for ReverseDialer.
type ReverseDialerOptions struct {
	OnDial     func(addr string, count int)
	OnConnect  func(addr string, index int, total int)
	Reconnect  bool
	RetryDelay time.Duration
}

// DefaultReverseDialerOptions returns the default configuration settings for ReverseDialer.
func DefaultReverseDialerOptions() ReverseDialerOptions {
	return ReverseDialerOptions{
		RetryDelay: 200 * time.Millisecond,
	}
}

// SetReverseDialerOption defines a function for configuring ReverseDialerOptions.
type SetReverseDialerOption func(o *ReverseDialerOptions)

// WithOnDialCallback sets a callback invoked when initial dialing begins.
func WithOnDialCallback(callback func(addr string, count int)) SetReverseDialerOption {
	return func(o *ReverseDialerOptions) {
		o.OnDial = callback
	}
}

// WithOnConnectCallback sets a callback invoked when a dialed connection is
// successfully established. index is the connection index (e.g., 1 to total),
// or -1 for reconnects.
func WithOnConnectCallback(callback func(addr string, index int, total int)) SetReverseDialerOption {
	return func(o *ReverseDialerOptions) {
		o.OnConnect = callback
	}
}

func WithReconnect(reconnect bool) SetReverseDialerOption {
	return func(o *ReverseDialerOptions) {
		o.Reconnect = reconnect
	}
}

// WithRetryDelay sets the delay between connection retry attempts.
func WithRetryDelay(delay time.Duration) SetReverseDialerOption {
	return func(o *ReverseDialerOptions) {
		o.RetryDelay = delay
	}
}

// ApplyReverseDialer applies the given options to the options struct.
func ApplyReverseDialer(o *ReverseDialerOptions, opts ...SetReverseDialerOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
