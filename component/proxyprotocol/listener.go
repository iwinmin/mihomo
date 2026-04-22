package proxyprotocol

import (
	"encoding/binary"
	"io"
	"net"
	"strings"
)

type Listener struct {
	net.Listener
}

func NewListener(l net.Listener) net.Listener {
	return &Listener{Listener: l}
}

// Accept implements net.Listener.
// It accepts a raw connection, peeks the first 4 bytes to detect PROXY protocol,
// and returns either a peekConn (for non-PROXY connections) or proxyConn (for PROXY connections).
func (l *Listener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}

	// Peek first 4 bytes to detect PROXY protocol header
	header := [4]byte{}
	n, err := conn.Read(header[:])
	if err != nil {
		return nil, err
	}

	// Check if this is PROXY protocol v1 or v2 header
	if isProxyProtocol(header[:n]) {
		srcAddr, err := parseProxyHeader(conn, header[:n])
		if err == nil {
			// Successfully parsed, return proxyConn with source address
			return newProxyConn(conn, srcAddr), nil
		}
		// Parse failed, fall through to treat as non-PROXY connection
		return conn, nil
	}

	// Non-PROXY connection: return peekConn with the peeked data to be restored
	return newPeekConn(conn, header[:n]), nil
}

// isProxyProtocol checks if the header matches PROXY protocol v1 or v2 signature.
// v1 starts with "PROXY", v2 starts with 0x0D 0x0A 0x0D 0x0A.
func isProxyProtocol(header []byte) bool {
	if len(header) < 4 {
		return false
	}
	// v1: starts with "PROXY"
	if string(header[:4]) == "PROX" {
		return true
	}
	// v2: starts with 0x0D 0x0A 0x0D 0x0A
	if header[0] == 0x0D && header[1] == 0x0A && header[2] == 0x0D && header[3] == 0x0A {
		return true
	}
	return false
}

// parseProxyHeader parses the PROXY protocol header and consumes all header bytes.
// The first few bytes have already been read and passed in header.
func parseProxyHeader(conn net.Conn, header []byte) (net.Addr, error) {
	if header[0] == 'P' {
		return parseV1(conn, header)
	}
	return parseV2(conn)
}

// parseV1 parses PROXY protocol v1 text format.
// The first bytes (starting with 'PROXY') have been read.
func parseV1(conn net.Conn, header []byte) (net.Addr, error) {
	// Read until \r\n
	buf := make([]byte, 0, 108)
	buf = append(buf, header...)

	for i := 4; i < 108; i++ {
		b := [1]byte{}
		_, err := conn.Read(b[:])
		if err != nil {
			return nil, err
		}
		buf = append(buf, b[0])
		if buf[i-1] == '\r' && buf[i] == '\n' {
			break
		}
	}

	line := strings.TrimSuffix(string(buf), "\r\n")

	if line == "PROXY UNKNOWN" {
		return nil, nil
	}

	parts := strings.Split(line, " ")
	if len(parts) < 6 {
		return nil, ErrInvalidHeader
	}

	srcIP := parts[2]
	srcPort := parts[4]

	srcAddr, err := net.ResolveTCPAddr("tcp", net.JoinHostPort(srcIP, srcPort))
	if err != nil {
		return nil, ErrInvalidHeader
	}

	return srcAddr, nil
}

// parseV2 parses PROXY protocol v2 binary format.
// The first 4 bytes (0x0D 0x0A 0x0D 0x0A) have been read.
func parseV2(conn net.Conn) (net.Addr, error) {
	// Read the remaining 12 bytes of the 16-byte fixed header
	header := [12]byte{}
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return nil, err
	}

	// Combine with the 4 bytes we already read
	// fullHeader := append(header, remaining[:]...)

	// Version at byte 4: [4-bit version=2][4-bit command]
	version := (header[0] >> 4) & 0x0F
	if version != 2 {
		return nil, ErrInvalidHeader
	}

	// Address family at byte 5
	family := header[1] & 0xF

	// Address length at bytes 8-9 (16-bit, network byte order)
	addrLen := binary.BigEndian.Uint16(header[4:6])

	// Read address data
	addrData := make([]byte, addrLen)
	if _, err := io.ReadFull(conn, addrData); err != nil {
		return nil, err
	}

	var srcPort uint16
	var srcIP net.IP

	switch family {
	case 0x01: // AF_INET (IPv4)
		if len(addrData) < 8 {
			return nil, ErrInvalidHeader
		}
		srcIP = net.IP(addrData[0:4])
		srcPort = binary.BigEndian.Uint16(addrData[4:6])
	case 0x02: // AF_INET6 (IPv6)
		if len(addrData) < 32 {
			return nil, ErrInvalidHeader
		}
		srcIP = net.IP(addrData[0:16])
		srcPort = binary.BigEndian.Uint16(addrData[16:18])
	default:
		return nil, ErrUnsupportedFamily
	}

	return &net.TCPAddr{IP: srcIP, Port: int(srcPort)}, nil
}

var (
	ErrInvalidHeader     = &protocolError{message: "invalid PROXY protocol header"}
	ErrUnsupportedFamily = &protocolError{message: "unsupported PROXY protocol address family"}
)

type protocolError struct {
	message string
}

func (e *protocolError) Error() string {
	return e.message
}
