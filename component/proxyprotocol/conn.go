package proxyprotocol

import (
	"net"
)

// peekConn wraps a net.Conn and stores data that needs to be restored.
// When Read() is called, it first returns the restored data, then delegates
// to the underlying connection.
type peekConn struct {
	net.Conn
	restored []byte // data that has been peeked and needs to be restored on Read
	size     int
}

// newPeekConn creates a peekConn with restored data.
func newPeekConn(conn net.Conn, restored []byte) *peekConn {
	return &peekConn{Conn: conn, restored: restored, size: len(restored)}
}

// Read first returns any restored data, then reads from the underlying connection.
func (c *peekConn) Read(b []byte) (n int, err error) {
	if c.size > 0 {
		n = copy(b, c.restored)
		c.restored = c.restored[n:]
		c.size -= n
		if n == len(b) {
			return n, nil
		}
		read, err := c.Conn.Read(b[n:])
		return n + read, err
	}

	return c.Conn.Read(b)
}

// Unwrap returns the underlying connection.
func (c *peekConn) Unwrap() net.Conn {
	return c.Conn
}

// proxyConn wraps a net.Conn and overrides RemoteAddr() to return
// the parsed PROXY protocol source address.
type proxyConn struct {
	net.Conn
	srcAddr net.Addr
}

// newProxyConn creates a proxyConn with the given source address.
func newProxyConn(conn net.Conn, srcAddr net.Addr) *proxyConn {
	return &proxyConn{Conn: conn, srcAddr: srcAddr}
}

// RemoteAddr returns the source address from PROXY protocol header.
func (c *proxyConn) RemoteAddr() net.Addr {
	return c.srcAddr
}

// Unwrap returns the underlying connection.
func (c *proxyConn) Unwrap() net.Conn {
	return c.Conn
}
