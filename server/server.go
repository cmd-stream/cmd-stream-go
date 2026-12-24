// Package server defines the types, utilities needed to create, configure, and
// manage a server.
package server

import (
	csrv "github.com/cmd-stream/cmd-stream-go/core/srv"
	dsrv "github.com/cmd-stream/cmd-stream-go/delegate/srv"
	hdlr "github.com/cmd-stream/cmd-stream-go/handler"
)

// New creates and configures the core Server.
func New[T any](invoker hdlr.Invoker[T], codec Codec[T], opts ...SetOption) (*csrv.Server, error) {
	o := DefaultOptions()
	Apply(&o, opts...)
	var (
		h                = hdlr.New(invoker, o.Handler...)
		adaptedCodec     = AdaptCodec(codec, o)
		transportFactory = NewTransportFactory(adaptedCodec, o.Transport...)
	)
	delegate, err := dsrv.New(o.Info, transportFactory, h, o.Delegate...)
	if err != nil {
		return nil, err
	}
	return csrv.New(delegate, o.Core...)
}
