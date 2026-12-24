package srv

import (
	"crypto/tls"
	"net"
	"sync"
	"time"

	dcln "github.com/cmd-stream/cmd-stream-go/delegate/cln"
)

// ReverseDialer manages a pool of reverse connections dialed to a target address.
type ReverseDialer struct {
	targetAddr string
	count      int
	listener   *DialedListener
	tlsConfig  *tls.Config
	closed     bool
	done       chan struct{}
	mu         sync.Mutex
	options    ReverseDialerOptions
}

// NewReverseDialer creates a new ReverseDialer.
func NewReverseDialer(addr string, count int, listener *DialedListener,
	tlsConfig *tls.Config, opts ...SetReverseDialerOption,
) *ReverseDialer {
	o := DefaultReverseDialerOptions()
	ApplyReverseDialer(&o, opts...)
	return &ReverseDialer{
		targetAddr: addr,
		count:      count,
		listener:   listener,
		tlsConfig:  tlsConfig,
		done:       make(chan struct{}),
		options:    o,
	}
}

// Start dials the initial connections.
func (d *ReverseDialer) Start() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}
	if d.options.OnDial != nil {
		d.options.OnDial(d.targetAddr, d.count)
	}
	go d.dialInitial()
}

// Reconnect dials a single new connection to replace a lost one.
func (d *ReverseDialer) Reconnect() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}
	go d.reconnectOne()
}

// ReconnectEnabled returns whether reconnection on connection loss is enabled.
func (d *ReverseDialer) ReconnectEnabled() bool {
	return d.options.Reconnect
}

// Close stops the dialer.
func (d *ReverseDialer) Close() {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.closed = true
	close(d.done)
	d.mu.Unlock()
}

func (d *ReverseDialer) dialInitial() {
	if d.count <= 0 {
		return
	}
	results := make(chan dialResult, d.count)
	for i := 1; i <= d.count; i++ {
		index := i
		go func() {
			conn, err := d.dialOnce()
			results <- dialResult{index: index, conn: conn, err: err}
		}()
	}
	dialResults, failed := collectDialResults(results, d.count)
	if failed {
		d.closeOnDialFailure(dialResults)
		return
	}
	d.handleDialSuccess(dialResults)
}

func (d *ReverseDialer) reconnectOne() {
	for {
		d.mu.Lock()
		closed := d.closed
		d.mu.Unlock()
		if closed {
			return
		}

		conn, err := d.dialOnce()
		if err == nil {
			d.listener.Add(conn)
			if d.options.OnConnect != nil {
				d.options.OnConnect(d.targetAddr, -1, d.count)
			}
			return
		}

		if dcln.IsTLSHandshakeError(err) {
			_ = d.listener.Close()
			return
		}

		timer := time.NewTimer(d.options.RetryDelay)
		select {
		case <-timer.C:
		case <-d.done:
			timer.Stop()
			return
		}
	}
}

func (d *ReverseDialer) dialOnce() (net.Conn, error) {
	d.mu.Lock()
	closed := d.closed
	d.mu.Unlock()
	if closed {
		return nil, net.ErrClosed
	}

	if d.tlsConfig != nil {
		return tls.Dial("tcp", d.targetAddr, d.tlsConfig)
	}
	return net.Dial("tcp", d.targetAddr)
}

func collectDialResults(results <-chan dialResult, count int) (
	resList []dialResult, failed bool,
) {
	resList = make([]dialResult, 0, count)

	for range count {
		res := <-results
		if res.err != nil {
			failed = true
		}
		resList = append(resList, res)
	}

	return resList, failed
}

func (d *ReverseDialer) closeOnDialFailure(dialResults []dialResult) {
	for _, res := range dialResults {
		if res.err == nil && res.conn != nil {
			_ = res.conn.Close()
		}
	}
	_ = d.listener.Close()
}

func (d *ReverseDialer) handleDialSuccess(dialResults []dialResult) {
	for _, res := range dialResults {
		d.listener.Add(res.conn)
		if d.options.OnConnect != nil {
			d.options.OnConnect(d.targetAddr, res.index, d.count)
		}
	}
}

// -----------------------------------------------------------------------------

type dialResult struct {
	index int
	conn  net.Conn
	err   error
}
