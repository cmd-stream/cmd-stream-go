package group

import "github.com/cmd-stream/cmd-stream-go/core"

// DispatchStrategy is a dispatch strategy.
type DispatchStrategy[T any] interface {
	Next(cmd core.Cmd[T]) (client Client[T], id ClientID)
	Get(id ClientID) (client Client[T], ok bool)
	Len() int
	Done() <-chan struct{}
	Close() error
	Error() error
}

// DispatchStrategyFactory is a factory for a dispatch strategy.
type DispatchStrategyFactory[T any] interface {
	New(clients []Client[T]) DispatchStrategy[T]
}
