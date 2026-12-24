package handler

import "time"

// Options represents the handler configuration options.
type Options struct {
	MaxConnAge         time.Duration
	CmdReceiveDuration time.Duration
	At                 bool
}

// WithCmdReceiveDuration sets the maximum time the Handler will wait for a
// Command. If no Command arrives within this duration, the connection is
// closed. A duration of 0 means the Handler will wait indefinitely.
func WithCmdReceiveDuration(d time.Duration) SetOption {
	return func(o *Options) { o.CmdReceiveDuration = d }
}

// WithMaxConnAge sets the maximum lifetime of a connection.
func WithMaxConnAge(d time.Duration) SetOption {
	return func(o *Options) { o.MaxConnAge = d }
}

// WithAt enables the "at" flag. When enabled, the Handler passes the Command's
// received timestamp to Invoker.Invoke().
func WithAt() SetOption {
	return func(o *Options) { o.At = true }
}

// SetOption defines a function for configuring Options.
type SetOption func(o *Options)

// Apply applies the given options to the Options struct.
func Apply(o *Options, opts ...SetOption) {
	for _, opt := range opts {
		if opt != nil {
			opt(o)
		}
	}
}
