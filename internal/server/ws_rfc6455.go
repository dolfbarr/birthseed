package server

import (
	"bufio"
	"crypto/sha1" //nolint:gosec // RFC 6455 mandates SHA-1 for Sec-WebSocket-Accept handshake
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

const (
	wsOpContinuation = 0x0
	wsOpText         = 0x1
	wsOpBinary       = 0x2
	wsOpClose        = 0x8
	wsOpPing         = 0x9
	wsOpPong         = 0xA
)

var (
	ErrWSFrameTooLarge = errors.New("ws: frame exceeds maximum allowed size")
	ErrWSClosed        = errors.New("ws: connection closed")
)

type wsConn struct {
	conn     net.Conn
	br       *bufio.Reader
	writeMu  sync.Mutex
	maxBytes int64
}

// upgradeWebSocket performs a strict pure-stdlib RFC 6455 server handshake with zero external dependencies.
func upgradeWebSocket(w http.ResponseWriter, r *http.Request, subprotocol string, maxBytes int64) (*wsConn, error) {
	if !headerContainsToken(r.Header.Get("Connection"), "upgrade") ||
		!strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		http.Error(w, "upgrade to websocket required", http.StatusUpgradeRequired)
		return nil, fmt.Errorf("missing websocket upgrade headers")
	}
	if strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")) != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		http.Error(w, "unsupported websocket version", http.StatusUpgradeRequired)
		return nil, fmt.Errorf("unsupported websocket version")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
		return nil, fmt.Errorf("missing Sec-WebSocket-Key")
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "websocket hijack unsupported", http.StatusInternalServerError)
		return nil, fmt.Errorf("ResponseWriter does not implement http.Hijacker")
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}

	accept := computeWSAccept(key)
	var hdr strings.Builder
	hdr.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	hdr.WriteString("Upgrade: websocket\r\n")
	hdr.WriteString("Connection: Upgrade\r\n")
	hdr.WriteString("Sec-WebSocket-Accept: ")
	hdr.WriteString(accept)
	hdr.WriteString("\r\n")
	if subprotocol != "" {
		hdr.WriteString("Sec-WebSocket-Protocol: ")
		hdr.WriteString(subprotocol)
		hdr.WriteString("\r\n")
	}
	hdr.WriteString("\r\n")
	if _, err := conn.Write([]byte(hdr.String())); err != nil {
		_ = conn.Close()
		return nil, err
	}

	if maxBytes <= 0 {
		maxBytes = MaxRPCFrameBytes
	}
	return &wsConn{
		conn:     conn,
		br:       rw.Reader,
		maxBytes: maxBytes,
	}, nil
}

func computeWSAccept(key string) string {
	h := sha1.New() //nolint:gosec // RFC 6455 Section 1.3 handshake requirement
	_, _ = h.Write([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func headerContainsToken(hdr, token string) bool {
	for _, part := range strings.Split(hdr, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}

func (c *wsConn) ReadMessage() ([]byte, error) {
	var msg []byte
	for {
		var h [2]byte
		if _, err := io.ReadFull(c.br, h[:]); err != nil {
			return nil, err
		}
		fin := (h[0] & 0x80) != 0
		opcode := h[0] & 0x0F
		masked := (h[1] & 0x80) != 0
		length := int64(h[1] & 0x7F)

		if !masked {
			_ = c.WriteClose(1002, "client frames must be masked")
			return nil, fmt.Errorf("ws: unmasked client frame")
		}
		switch length {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return nil, err
			}
			length = int64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(c.br, ext[:]); err != nil {
				return nil, err
			}
			u := binary.BigEndian.Uint64(ext[:])
			if u > uint64(c.maxBytes) {
				_ = c.WriteClose(1009, "message too large")
				return nil, ErrWSFrameTooLarge
			}
			length = int64(u) // #nosec G115 -- bounded by c.maxBytes
		}
		if int64(len(msg))+length > c.maxBytes {
			_ = c.WriteClose(1009, "message too large")
			return nil, ErrWSFrameTooLarge
		}

		var maskKey [4]byte
		if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
			return nil, err
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(c.br, payload); err != nil {
			return nil, err
		}
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}

		switch opcode {
		case wsOpClose:
			_ = c.WriteClose(1000, "")
			return nil, ErrWSClosed
		case wsOpPing:
			_ = c.writeFrame(wsOpPong, payload)
			continue
		case wsOpPong:
			continue
		case wsOpText, wsOpBinary, wsOpContinuation:
			msg = append(msg, payload...)
			if fin {
				return msg, nil
			}
		default:
			_ = c.WriteClose(1002, "unsupported opcode")
			return nil, fmt.Errorf("ws: unsupported opcode %d", opcode)
		}
	}
}

func (c *wsConn) WriteText(payload []byte) error {
	return c.writeFrame(wsOpText, payload)
}

func (c *wsConn) WriteClose(code uint16, reason string) error {
	buf := make([]byte, 2+len(reason))
	binary.BigEndian.PutUint16(buf[:2], code)
	copy(buf[2:], reason)
	return c.writeFrame(wsOpClose, buf)
}

func (c *wsConn) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	header := make([]byte, 0, 10)
	header = append(header, 0x80|opcode)
	n := len(payload)
	switch {
	case n < 126:
		header = append(header, byte(n))
	case n <= 65535:
		var ext [2]byte
		binary.BigEndian.PutUint16(ext[:], uint16(n)) // #nosec G115 -- guarded by n <= 65535
		header = append(header, 126, ext[0], ext[1])
	default:
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n)) // #nosec G115 -- non-negative slice length
		header = append(header, 127)
		header = append(header, ext[:]...)
	}
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

func (c *wsConn) Close() error {
	return c.conn.Close()
}
