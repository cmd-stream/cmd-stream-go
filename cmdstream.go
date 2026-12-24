// Package cmdstream provides high-level APIs for creating and managing
// cmd-stream client and server.
package cmdstream

import (
	"crypto/tls"
	"net"

	cln "github.com/cmd-stream/cmd-stream-go/client"
	"github.com/cmd-stream/cmd-stream-go/core"
	ccln "github.com/cmd-stream/cmd-stream-go/core/cln"
	csrv "github.com/cmd-stream/cmd-stream-go/core/srv"
	dcln "github.com/cmd-stream/cmd-stream-go/delegate/cln"
	grp "github.com/cmd-stream/cmd-stream-go/group"
	hdlr "github.com/cmd-stream/cmd-stream-go/handler"
	sndr "github.com/cmd-stream/cmd-stream-go/sender"
	srv "github.com/cmd-stream/cmd-stream-go/server"
	tcln "github.com/cmd-stream/cmd-stream-go/transport/cln"
	retry "github.com/cmd-stream/cmd-stream-go/transport/retry"
)

// NewClient creates and initializes a Client with the specified codec and
// connection. It simplifies the setup process by automatically assembling the
// underlying transport and delegate layers.
func NewClient[T any](codec cln.Codec[T], conn net.Conn,
	opts ...cln.SetOption,
) (client *ccln.Client[T], err error) {
	o := cln.DefaultOptions()
	cln.Apply(&o, opts...)
	var (
		delegate     core.ClientDelegate[T]
		adaptedCodec = cln.AdaptCodec(codec, o)
		transport    = tcln.New(conn, adaptedCodec, o.Transport...)
	)
	delegate, err = dcln.New(o.Info, transport, o.Delegate...)
	if err != nil {
		err = core.NewError(err)
		return
	}
	if o.Keepalive != nil {
		delegate = dcln.NewKeepalive(delegate, o.Keepalive...)
	}
	client = ccln.New(delegate, o.Base...)
	return
}

// NewReconnectClient creates a Client with automatic reconnection support. It
// uses the provided factory to establish new connections if the current one is
// lost.
func NewReconnectClient[T any](codec cln.Codec[T],
	factory cln.ConnFactory, opts ...cln.SetOption,
) (client *ccln.Client[T], err error) {
	o := cln.DefaultOptions()
	cln.Apply(&o, opts...)
	var (
		delegate         core.ClientDelegate[T]
		adaptedCodec     = cln.AdaptCodec(codec, o)
		transportFactory = cln.NewTransportFactory(adaptedCodec, factory, o.Transport...)
	)
	delegate, err = dcln.NewReconnect(o.Info, transportFactory, o.Delegate...)
	if err != nil {
		err = core.NewError(err)
		return
	}
	if o.Keepalive != nil {
		delegate = dcln.NewKeepalive(delegate, o.Keepalive...)
	}
	client = ccln.New(delegate, o.Base...)
	return
}

// NewServer creates a Server that handles incoming Commands using the provided
// receiver. It automatically configures the transport layer and command handler
// using the specified codec and options.
func NewServer[T any](receiver T, codec srv.Codec[T],
	opts ...srv.SetOption,
) (server *csrv.Server, err error) {
	return NewServerWithInvoker(srv.NewInvoker(receiver), codec, opts...)
}

// NewReverseServer creates a ReverseServer that initiates connections to the
// specified target address and handles incoming Commands using the provided
// receiver.
//
// By default, it automatically configures reconnection support to dial back to
// the client if any established reverse connection is lost.
func NewReverseServer[T any](addr string, receiver T, codec srv.Codec[T],
	opts ...srv.SetOption,
) (server *srv.ReverseServer, err error) {
	return NewReverseServerWithInvoker(addr, srv.NewInvoker(receiver), codec,
		opts...)
}

// NewReverseServerWithInvoker creates a ReverseServer that initiates
// connections to the specified target address and uses the specified invoker to
// handle incoming Commands.
//
// By default, it automatically configures reconnection support to dial back to
// the client if any established reverse connection is lost.
func NewReverseServerWithInvoker[T any](addr string, invoker hdlr.Invoker[T],
	codec srv.Codec[T], opts ...srv.SetOption,
) (server *srv.ReverseServer, err error) {
	server, err = srv.NewReverseServer(addr, invoker, codec, opts...)
	if err != nil {
		err = core.NewError(err)
	}
	return
}

// NewServerWithInvoker creates a new Server that uses the specified invoker to
// handle incoming Commands. It automatically configures the transport layer and
// command handler using the provided codec and options.
func NewServerWithInvoker[T any](invoker hdlr.Invoker[T], codec srv.Codec[T],
	opts ...srv.SetOption,
) (server *csrv.Server, err error) {
	server, err = srv.New(invoker, codec, opts...)
	if err != nil {
		err = core.NewError(err)
	}
	return
}

// NewGroup creates a Group containing the specified number of clients. It uses
// a dispatch strategy (Round-Robin by default) to distribute Commands across
// the pool of clients.
func NewGroup[T any](clientsCount int, codec cln.Codec[T],
	factory cln.ConnFactory, opts ...grp.SetOption[T],
) (group grp.Group[T], err error) {
	if clientsCount <= 0 {
		err = core.NewError(grp.ErrInvalidClientsCount)
		return
	}
	o := grp.DefaultOptions[T]()
	if err = grp.Apply(&o, opts...); err != nil {
		return
	}

	var clients []grp.Client[T]
	if o.Reconnect {
		clients, err = makeReconnectClients(clientsCount, codec, factory,
			o.ClientOpts...)
	} else {
		clients, err = makeClients(clientsCount, codec, factory, o.ClientOpts...)
	}
	if err != nil {
		for _, client := range clients {
			_ = client.Close()
		}
		err = core.NewError(err)
		return
	}
	strategy := o.Factory.New(clients)
	group = grp.New(strategy)
	return
}

// NewSender creates a high-level Sender that connects to the specified network
// address. It encapsulates a Client Group and provides a simplified interface
// for sending Commands.
func NewSender[T any](addr string, codec cln.Codec[T],
	opts ...sndr.SetMakeOption[T],
) (sender sndr.Sender[T], err error) {
	var connFactory cln.ConnFactoryFn
	o := sndr.DefaultMakeOptions[T]()
	if err = sndr.ApplyMake(&o, opts...); err != nil {
		return
	}
	if o.TLSConfig == nil {
		connFactory = func() (net.Conn, error) {
			return net.Dial("tcp", addr)
		}
	} else {
		connFactory = func() (net.Conn, error) {
			return tls.Dial("tcp", addr, o.TLSConfig)
		}
	}
	g, err := NewGroup(o.ClientsCount, codec, connFactory, o.Group...)
	if err != nil {
		return
	}
	sender = sndr.New(g, o.Sender...)
	return
}

// NewReverseSender creates a high-level Sender that listens on the provided listener
// and accepts incoming reverse-dialed connections to form a client Group.
//
// By default, the listener is wrapped in a retrying listener (`retry.NewListener`)
// to retry on temporary errors, and the underlying group is configured with
// automatic reconnection support (grp.WithReconnect) to automatically re-accept
// dropped connections.
func NewReverseSender[T any](listener net.Listener, codec cln.Codec[T],
	opts ...sndr.SetMakeOption[T],
) (sender sndr.Sender[T], err error) {
	o := sndr.DefaultMakeOptions[T]()
	if err = sndr.ApplyMake(&o, opts...); err != nil {
		return
	}
	var (
		retryListener = retry.NewListener(listener, o.Listener...)
		connFactory   = tcln.NewListenerConnFactory(retryListener)
		// Force grp.WithReconnect to ensure the group automatically waits to
		// re-accept dropped connections.
		grpOpts = append([]grp.SetOption[T]{grp.WithReconnect[T]()}, o.Group...)
	)
	g, err := NewGroup(o.ClientsCount, codec, connFactory, grpOpts...)
	if err != nil {
		return
	}
	sender = sndr.New(g, o.Sender...)
	return
}

func makeClients[T any](count int, codec cln.Codec[T],
	factory cln.ConnFactory, opts ...cln.SetOption,
) (clients []grp.Client[T], err error) {
	clients = make([]grp.Client[T], 0, count)
	var conn net.Conn
	for range count {
		conn, err = factory.New()
		if err != nil {
			return
		}
		var c *ccln.Client[T]
		c, err = NewClient(codec, conn, opts...)
		if err != nil {
			return
		}
		clients = append(clients, c)
	}
	return
}

func makeReconnectClients[T any](count int, codec cln.Codec[T],
	factory cln.ConnFactory, opts ...cln.SetOption,
) (sl []grp.Client[T], err error) {
	sl = make([]grp.Client[T], 0, count)
	for range count {
		var c *ccln.Client[T]
		c, err = NewReconnectClient(codec, factory, opts...)
		if err != nil {
			return
		}
		sl = append(sl, c)
	}
	return
}
