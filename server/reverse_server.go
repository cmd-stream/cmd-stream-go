package server

import (
	"net"

	csrv "github.com/cmd-stream/cmd-stream-go/core/srv"
	hdlr "github.com/cmd-stream/cmd-stream-go/handler"
	tsrv "github.com/cmd-stream/cmd-stream-go/transport/srv"
)

type ReverseServer struct {
	server   *csrv.Server
	listener *tsrv.DialedListener
	dialer   *tsrv.ReverseDialer
}

// NewReverseServer creates a new ReverseServer that initiates connections to the
// specified target address and processes incoming Commands using the provided invoker.
func NewReverseServer[T any](addr string, invoker hdlr.Invoker[T],
	codec Codec[T], opts ...SetOption,
) (reverseServer *ReverseServer, err error) {
	o := DefaultOptions()
	Apply(&o, opts...)

	cOpts := csrv.DefaultOptions()
	csrv.Apply(&cOpts, o.Core...)

	var (
		workerCount = o.workersCount()
		listener    = tsrv.NewDialedListener(workerCount)
		dialer      = tsrv.NewReverseDialer(addr, workerCount, listener,
			cOpts.TLSConfig, o.Dialer...)
	)
	if dialer.ReconnectEnabled() {
		opts = append(opts, wrapLostConnCallback(dialer.Reconnect, o))
	}

	server, err := New(invoker, codec, opts...)
	if err != nil {
		return
	}
	return &ReverseServer{
		server:   server,
		listener: listener,
		dialer:   dialer,
	}, nil
}

func (s *ReverseServer) Serve() error {
	s.dialer.Start()
	return s.server.Serve(s.listener)
}

func (s *ReverseServer) Close() error {
	s.dialer.Close()
	return s.server.Close()
}

func wrapLostConnCallback(reconnect func(), o Options) SetOption {
	cOpts := csrv.DefaultOptions()
	csrv.Apply(&cOpts, o.Core...)
	userCallback := cOpts.LostConnCallback

	wrappedCallback := func(addr net.Addr, err error) {
		reconnect()
		if userCallback != nil {
			userCallback(addr, err)
		}
	}
	return WithCore(csrv.WithLostConnCallback(wrappedCallback))
}
