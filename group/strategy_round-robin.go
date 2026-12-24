package group

import (
	"errors"
	"sync/atomic"

	"github.com/cmd-stream/cmd-stream-go/core"
)

// RoundRobinStrategy implements a round-robin dispatch strategy.
type RoundRobinStrategy[T any] struct {
	sl     []Client[T]
	length int64
	i      *int64
	done   chan struct{}
}

// NewRoundRobinStrategy creates a new RoundRobinStrategy.
func NewRoundRobinStrategy[T any](sl []Client[T]) RoundRobinStrategy[T] {
	var i int64
	done := make(chan struct{})
	go func() {
		for _, client := range sl {
			<-client.Done()
		}
		close(done)
	}()
	return RoundRobinStrategy[T]{sl: sl, length: int64(len(sl)), i: &i, done: done}
}

// Next returns the next element and its index in the slice, following a
// round-robin strategy. The index is incremented atomically to ensure
// thread-safety in concurrent environments.
func (s RoundRobinStrategy[T]) Next(cmd core.Cmd[T]) (client Client[T], id ClientID) {
	if s.length == 0 {
		return
	}
	val := (atomic.AddInt64(s.i, 1) - 1) % s.length
	return s.sl[val], ClientID(val)
}

// Get retrieves an element by its ID (index in this case).
func (s RoundRobinStrategy[T]) Get(id ClientID) (client Client[T], ok bool) {
	val := int64(id)
	if val < 0 || val >= s.length {
		return client, false
	}
	return s.sl[val], true
}

// Len returns the number of elements in the strategy.
func (s RoundRobinStrategy[T]) Len() int {
	return int(s.length)
}

// Close closes all elements.
func (s RoundRobinStrategy[T]) Close() (err error) {
	for _, client := range s.sl {
		err = errors.Join(err, client.Close())
	}
	return
}

// Error returns joint error of all elements.
func (s RoundRobinStrategy[T]) Error() (err error) {
	for _, client := range s.sl {
		err = errors.Join(err, client.Error())
	}
	return
}

// Done returns a channel that is closed when all elements are done.
func (s RoundRobinStrategy[T]) Done() <-chan struct{} {
	return s.done
}

// RoundRobinStrategyFactory is a factory for a round-robin dispatch strategy.
type RoundRobinStrategyFactory[T any] struct{}

// New creates a new round-robin dispatch strategy.
func (RoundRobinStrategyFactory[T]) New(
	clients []Client[T],
) DispatchStrategy[T] {
	return NewRoundRobinStrategy(clients)
}
