package retry

import "time"

const (
	// DefaultMinBackoff is the minimum backoff delay after a transient accept error.
	DefaultMinBackoff = 5 * time.Millisecond
	// DefaultMaxBackoff is the maximum backoff delay.
	DefaultMaxBackoff = time.Second
)

// Options represents the configurations for a retrying Listener.
type Options struct {
	OnError func(err error) bool
	Backoff func(err error, attempt int) time.Duration
}

// DefaultOptions returns the default Options.
func DefaultOptions() Options {
	return Options{Backoff: DefaultBackoff}
}

// DefaultBackoff is the default backoff strategy.
func DefaultBackoff(err error, attempt int) time.Duration {
	if ne, ok := err.(interface{ Temporary() bool }); ok && ne.Temporary() {
		// Exponential backoff up to DefaultMaxBackoff
		return min(DefaultMinBackoff*time.Duration(1<<uint(attempt)), DefaultMaxBackoff)
	}
	return 0
}

// SetOption defines a function for configuring Options.
type SetOption func(o *Options)

// WithOnError sets a callback to be invoked on listener accept errors.
// If the callback returns false, the Accept loop stops and returns the error.
func WithOnError(cb func(err error) bool) SetOption {
	return func(o *Options) {
		o.OnError = cb
	}
}

// WithBackoff sets a custom backoff strategy.
// The strategy function receives the error and the current attempt count,
// and returns the duration to sleep before the next Accept attempt.
func WithBackoff(strategy func(err error, attempt int) time.Duration) SetOption {
	return func(o *Options) {
		o.Backoff = strategy
	}
}

// Apply applies the given options to the Options struct.
func Apply(o *Options, opts ...SetOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
