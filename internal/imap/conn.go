package imap

import (
	"net"
	"sync"
	"time"
)

// DefaultTimeout is how long the connection may wait on the server when
// IMAP_TIMEOUT_SECONDS is unset.
const DefaultTimeout = 60 * time.Second

// idleConn puts an idle timeout on a connection while the client is waiting
// on the server. Each Read and Write gets a fresh deadline, so a FETCH that
// keeps streaming runs to the end however long the backlog takes, while a
// server that stops sending is cut off after timeout.
//
// The deadline only applies while armed. Between exchanges the client parses
// and stores the batch while the server owes it nothing, and the reader
// goroutine go-imap keeps blocked in Read must not time out then.
//
// go-imap clears the deadline at the start of every command when its own
// Timeout is unset, so the deadline setters are no-ops here and arm and
// disarm are the only way to change it.
type idleConn struct {
	net.Conn
	timeout time.Duration

	// mu orders arm and disarm against the deadline a Read or Write sets,
	// so a Read that starts as the client disarms can't leave a deadline
	// on an idle connection.
	mu    sync.Mutex
	armed bool
}

// newIdleConn returns conn armed, so the TLS handshake, the greeting and the
// CAPABILITY probe go-imap sends before handing back a client are bounded.
func newIdleConn(conn net.Conn, timeout time.Duration) *idleConn {
	c := &idleConn{Conn: conn, timeout: timeout}
	c.arm()
	return c
}

func (c *idleConn) Read(b []byte) (int, error) {
	if err := c.extend(c.Conn.SetReadDeadline); err != nil {
		return 0, err
	}
	return c.Conn.Read(b)
}

func (c *idleConn) Write(b []byte) (int, error) {
	if err := c.extend(c.Conn.SetWriteDeadline); err != nil {
		return 0, err
	}
	return c.Conn.Write(b)
}

func (c *idleConn) extend(set func(time.Time) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.armed {
		return nil
	}
	return set(time.Now().Add(c.timeout))
}

// arm bounds the exchange that is about to start, including a Read already
// blocked on the connection. A deadline error only comes from a closed
// connection, which the exchange itself then reports.
func (c *idleConn) arm() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.armed = true
	_ = c.Conn.SetDeadline(time.Now().Add(c.timeout))
}

func (c *idleConn) disarm() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.armed = false
	_ = c.Conn.SetDeadline(time.Time{})
}

func (c *idleConn) SetDeadline(time.Time) error      { return nil }
func (c *idleConn) SetReadDeadline(time.Time) error  { return nil }
func (c *idleConn) SetWriteDeadline(time.Time) error { return nil }

// idleDialer hands go-imap an armed idleConn and keeps it, so the client can
// arm it again for each later exchange.
type idleDialer struct {
	timeout time.Duration
	conn    *idleConn
}

func (d *idleDialer) Dial(network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: d.timeout}
	conn, err := dialer.Dial(network, addr)
	if err != nil {
		return nil, err
	}
	d.conn = newIdleConn(conn, d.timeout)
	return d.conn, nil
}
