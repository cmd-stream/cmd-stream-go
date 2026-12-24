// Package group provides client grouping and load-balancing, managing multiple
// clients as a single logical unit.
package group

import (
	"errors"
	"time"

	"github.com/cmd-stream/cmd-stream-go/core"
)

// Group represents a group of clients that distributes the load across multiple
// connections using a dispatch strategy.
type Group[T any] struct {
	strategy DispatchStrategy[T]
}

// New creates a new Group.
func New[T any](strategy DispatchStrategy[T]) Group[T] {
	return Group[T]{strategy}
}

// Send sends a Command to the server using the dispatch strategy, delivering
// Results to the provided channel.
//
// Each Command is assigned a unique sequence number per client, starting from 1;
// 0 is reserved for Ping-Pong.
func (s Group[T]) Send(cmd core.Cmd[T], results chan<- core.AsyncResult) (
	seq core.Seq, clientID ClientID, n int, err error,
) {
	client, id := s.strategy.Next(cmd)
	if client == nil {
		err = NewGroupError(errors.New("no clients available"))
		return
	}
	clientID = id
	seq, n, err = client.Send(cmd, results)
	if err != nil {
		err = NewGroupError(err)
	}
	return
}

// SendWithDeadline is like Send, but with a deadline.
func (s Group[T]) SendWithDeadline(deadline time.Time, cmd core.Cmd[T],
	results chan<- core.AsyncResult,
) (seq core.Seq, clientID ClientID, n int, err error) {
	client, id := s.strategy.Next(cmd)
	if client == nil {
		err = NewGroupError(errors.New("no clients available"))
		return
	}
	clientID = id
	seq, n, err = client.SendWithDeadline(deadline, cmd, results)
	if err != nil {
		err = NewGroupError(err)
	}
	return
}

// Has checks if the Command with the specified sequence number was sent and is
// still waiting for a Result.
func (s Group[T]) Has(seq core.Seq, clientID ClientID) (ok bool) {
	client, ok := s.strategy.Get(clientID)
	if !ok {
		return false
	}
	return client.Has(seq)
}

// Forget makes the Client forget about the Command.
//
// Results of the forgotten Command are passed to UnexpectedResultCallback.
func (s Group[T]) Forget(seq core.Seq, clientID ClientID) {
	if client, ok := s.strategy.Get(clientID); ok {
		client.Forget(seq)
	}
}

// Size returns the number of clients within this Group.
func (s Group[T]) Size() int {
	return s.strategy.Len()
}

// Done returns a channel that is closed when the Group terminates.
func (s Group[T]) Done() <-chan struct{} {
	return s.strategy.Done()
}

// Error returns joint error of all clients.
func (s Group[T]) Error() error {
	return s.strategy.Error()
}

// Close terminates all clients.
func (s Group[T]) Close() error {
	err := s.strategy.Close()
	if err != nil {
		err = NewGroupError(err)
	}
	return err
}
