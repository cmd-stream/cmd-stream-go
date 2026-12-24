// Package handler provides a connection handler for the cmd-stream server.
//
// It implements the ServerTransportHandler interface from the delegate package
// and executes each Command concurrently using the Invoker.
package handler

import (
	"context"
	"sync"
	"time"

	"github.com/cmd-stream/cmd-stream-go/core"
	dlgt "github.com/cmd-stream/cmd-stream-go/delegate"
)

// Handler implements the dlgt.ServerTransportHandler interface.
//
// It receives Commands sequentially and executes each in a separate goroutine
// using the Invoker.
//
// If an error occurs, the Handler closes the transport connection.
type Handler[T any] struct {
	invoker Invoker[T]
	options Options
}

// New creates a new Handler.
func New[T any](invoker Invoker[T], opts ...SetOption) *Handler[T] {
	o := Options{}
	Apply(&o, opts...)
	return &Handler[T]{
		invoker: invoker,
		options: o,
	}
}

// Handle processes incoming commands on the given transport.
func (h *Handler[T]) Handle(ctx context.Context, transport dlgt.ServerTransport[T]) error {
	var (
		wg              = &sync.WaitGroup{}
		ownCtx, cancel  = context.WithCancelCause(ctx)
		maxConnAgeTimer = h.startMaxConnAgeTimer(cancel)
	)

	wg.Add(1)
	go h.receiveLoop(ownCtx, cancel, transport, wg)
	<-ownCtx.Done()

	// Ensure the timer is stopped if the connection terminates earlier
	if maxConnAgeTimer != nil {
		maxConnAgeTimer.Stop()
	}

	_ = transport.Close()
	wg.Wait()
	return context.Cause(ownCtx)
}

func (h *Handler[T]) startMaxConnAgeTimer(cancel context.CancelCauseFunc) *time.Timer {
	if h.options.MaxConnAge != 0 {
		return time.AfterFunc(h.options.MaxConnAge, func() {
			cancel(ErrMaxConnAge)
		})
	}
	return nil
}

func (h *Handler[T]) receiveLoop(ctx context.Context, cancel context.CancelCauseFunc,
	transport dlgt.ServerTransport[T],
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	var (
		flushFlag uint32
		mu        = &sync.Mutex{}
	)
	for {
		if h.options.CmdReceiveDuration != 0 {
			deadline := time.Now().Add(h.options.CmdReceiveDuration)
			if err := transport.SetReceiveDeadline(deadline); err != nil {
				cancel(err)
				return
			}
		}
		seq, cmd, n, err := transport.Receive()
		if err != nil {
			cancel(err)
			return
		}
		proxy := Proxy[T]{
			transport: transport,
			flushFlag: &flushFlag,
			mu:        mu,
			seq:       seq,
		}
		if h.options.At {
			proxy.at = time.Now()
		}
		// TODO: Add an optional synchronous pre-invoke check (e.g., memory/admission
		// control) before spawning the goroutine to prevent memory flooding.
		wg.Add(1)
		go func(cmd core.Cmd[T], n int, proxy Proxy[T]) {
			defer wg.Done()
			if err := h.invoker.Invoke(ctx, n, cmd, proxy); err != nil {
				cancel(err)
			}
		}(cmd, n, proxy)
	}
}
