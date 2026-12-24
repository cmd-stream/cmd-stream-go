package srv

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"sync"
	"testing"
	"time"
)

func TestDialedListener(t *testing.T) {
	l := NewDialedListener(10)
	defer l.Close()

	// Address should be dummy
	addr := l.Addr()
	if addr.Network() != "tcp" {
		t.Errorf("expected network tcp, got %s", addr.Network())
	}

	// Test SetDeadline timeout
	if err := l.SetDeadline(time.Now().Add(5 * time.Millisecond)); err != nil {
		t.Errorf("SetDeadline failed: %v", err)
	}
	_, err := l.Accept()
	if err == nil {
		t.Error("expected Accept to fail due to deadline")
	}
	if netErr, ok := err.(net.Error); !ok || !netErr.Timeout() {
		t.Errorf("expected net.Error with Timeout() == true, got %v", err)
	}

	// Clear deadline
	if err := l.SetDeadline(time.Time{}); err != nil {
		t.Errorf("clearing SetDeadline failed: %v", err)
	}

	// Test Add and Accept
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	l.Add(c1)

	accepted, err := l.Accept()
	if err != nil {
		t.Fatalf("Accept failed: %v", err)
	}
	if accepted != c1 {
		t.Errorf("accepted connection did not match added one")
	}

	// Test Close closes accept channel
	errCh := make(chan error, 1)
	go func() {
		_, err := l.Accept()
		errCh <- err
	}()

	time.Sleep(10 * time.Millisecond)
	l.Close()

	select {
	case err := <-errCh:
		if err == nil || err.Error() != "listener closed" {
			t.Errorf("expected 'listener closed' error, got %v", err)
		}
	case <-time.After(100 * time.Millisecond):
		t.Errorf("Accept did not unblock after Close")
	}
}

func TestReverseDialer(t *testing.T) {
	// Start a local listener for the dialer to dial to
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start listener: %v", err)
	}
	defer ln.Close()

	targetAddr := ln.Addr().String()
	dl := NewDialedListener(2)
	defer dl.Close()

	var mu sync.Mutex
	dialedAddr := ""
	connectedAddr := ""
	dialedCount := 0
	connectedCount := 0

	dialer := NewReverseDialer(targetAddr, 2, dl, nil,
		WithOnDialCallback(func(addr string, count int) {
			mu.Lock()
			dialedAddr = addr
			dialedCount = count
			mu.Unlock()
		}),
		WithOnConnectCallback(func(addr string, index, total int) {
			mu.Lock()
			connectedAddr = addr
			connectedCount++
			mu.Unlock()
		}),
	)
	defer dialer.Close()

	// Run accept loop on target listener in background
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	dialer.Start()

	// Wait for connections to be processed
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	if dialedAddr != targetAddr {
		t.Errorf("expected dialedAddr %s, got %s", targetAddr, dialedAddr)
	}
	if connectedAddr != targetAddr {
		t.Errorf("expected connectedAddr %s, got %s", targetAddr, connectedAddr)
	}
	if dialedCount != 2 {
		t.Errorf("expected dialed count 2, got %d", dialedCount)
	}
	if connectedCount != 2 {
		t.Errorf("expected connected count 2, got %d", connectedCount)
	}
	mu.Unlock()
}

type mockConn struct {
	net.Conn
	closed bool
	mu     sync.Mutex
}

func (c *mockConn) Close() error {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
	return nil
}

func (c *mockConn) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

func TestDialedListener_Close_DrainsAndCloses(t *testing.T) {
	l := NewDialedListener(5)

	conn1 := &mockConn{}
	conn2 := &mockConn{}

	l.Add(conn1)
	l.Add(conn2)

	if err := l.Close(); err != nil {
		t.Fatalf("unexpected error closing listener: %v", err)
	}

	if !conn1.isClosed() {
		t.Error("expected conn1 to be closed by listener Close()")
	}
	if !conn2.isClosed() {
		t.Error("expected conn2 to be closed by listener Close()")
	}
}

func TestDialedListener_Add_NoDeadlock(t *testing.T) {
	l := NewDialedListener(1)

	conn1 := &mockConn{}
	conn2 := &mockConn{}

	l.Add(conn1)

	addDone := make(chan struct{})
	go func() {
		l.Add(conn2)
		close(addDone)
	}()

	// Wait a bit to ensure the goroutine is blocked on Add
	time.Sleep(50 * time.Millisecond)

	select {
	case <-addDone:
		t.Error("Add should have blocked because capacity is 1")
	default:
	}

	// Close should unblock Add and close the connections
	if err := l.Close(); err != nil {
		t.Fatalf("unexpected error closing listener: %v", err)
	}

	select {
	case <-addDone:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Add did not unblock after listener Close()")
	}

	if !conn1.isClosed() {
		t.Error("expected conn1 to be closed")
	}
	if !conn2.isClosed() {
		t.Error("expected conn2 to be closed")
	}
}

func TestReverseDialer_FailFastOnInit(t *testing.T) {
	dl := NewDialedListener(1)
	defer dl.Close()

	// Dial to an invalid/unused port so initial dial fails fast
	dialer := NewReverseDialer("127.0.0.1:54321", 1, dl, nil)
	defer dialer.Close()

	dialer.Start()

	// Accept should return "listener closed" quickly because initial dial failed
	_, err := dl.Accept()
	if err == nil || err.Error() != "listener closed" {
		t.Errorf("expected 'listener closed' error on initial dial failure, got %v", err)
	}
}

func TestReverseDialer_RetryDelay(t *testing.T) {
	dl := NewDialedListener(1)
	defer dl.Close()

	// Dial to an invalid/unused port so it fails and retries
	dialer := NewReverseDialer("127.0.0.1:54321", 1, dl, nil,
		WithRetryDelay(10*time.Millisecond),
	)

	start := time.Now()
	dialer.Start()

	// Let it attempt to dial and fail a few times
	time.Sleep(50 * time.Millisecond)

	dialer.Close()
	elapsed := time.Since(start)

	// Since we set RetryDelay to 10ms, closing should be fast and clean.
	if elapsed > 150*time.Millisecond {
		t.Errorf("expected Close to terminate dialer quickly, elapsed: %v", elapsed)
	}
}

func generateSelfSignedCert() (tls.Certificate, error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"Test"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, err
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})

	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privBytes})

	return tls.X509KeyPair(certPEM, keyPEM)
}

func TestReverseDialer_TLS(t *testing.T) {
	cert, err := generateSelfSignedCert()
	if err != nil {
		t.Fatalf("failed to generate cert: %v", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", tlsConfig)
	if err != nil {
		t.Fatalf("failed to listen on TLS: %v", err)
	}
	defer ln.Close()

	targetAddr := ln.Addr().String()
	dl := NewDialedListener(1)
	defer dl.Close()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		tlsConn, ok := conn.(*tls.Conn)
		if ok {
			_ = tlsConn.Handshake()
		}
	}()

	clientTLSConfig := &tls.Config{
		InsecureSkipVerify: true,
	}

	dialer := NewReverseDialer(targetAddr, 1, dl, clientTLSConfig)
	defer dialer.Close()

	dialer.Start()

	// Wait for the connection to be established
	time.Sleep(100 * time.Millisecond)

	wg.Wait()
}

