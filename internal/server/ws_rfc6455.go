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
	"time"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

const (
	wsOpContinuation = 0x0
	wsOpText         = 0x1
	wsOpBinary       = 0x2
	wsOpClose        = 0x8
	wsOpPing         = 0x9
	wsOpPong         = 0xA

	maxWSControlFrameBytes = 125
	maxWSFragments         = 64
	wsReadChunkBytes       = 16 << 10 // 16 KiB incremental read chunk cap (QA-36)

	DefaultWSReadTimeout  = 60 * time.Second
	DefaultWSWriteTimeout = 15 * time.Second
	DefaultWSPingInterval = 25 * time.Second
)

var (
	ErrWSFrameTooLarge = errors.New("ws: frame exceeds maximum allowed size")
	ErrWSClosed        = errors.New("ws: connection closed")
)

type wsConn struct {
	conn         net.Conn
	br           *bufio.Reader
	writeMu      sync.Mutex
	maxBytes     int64
	readTimeout  time.Duration
	writeTimeout time.Duration
}

// upgradeWebSocket performs a strict pure-stdlib RFC 6455 server handshake with zero external dependencies.
func upgradeWebSocket(w http.ResponseWriter, r *http.Request, subprotocol string, maxBytes int64, readTimeout, writeTimeout time.Duration) (*wsConn, error) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return nil, fmt.Errorf("ws: upgrade requires GET method, got %s", r.Method)
	}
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

	if readTimeout <= 0 {
		readTimeout = DefaultWSReadTimeout
	}
	if writeTimeout <= 0 {
		writeTimeout = DefaultWSWriteTimeout
	}
	// Clear any deadlines inherited from http.Server so live WebSocket connections are governed
	// exclusively by per-frame WS read/write deadlines and ping/pong liveness checks.
	_ = conn.SetDeadline(time.Time{})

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
	_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	if _, err := conn.Write([]byte(hdr.String())); err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetWriteDeadline(time.Time{})

	if maxBytes <= 0 {
		maxBytes = MaxRPCFrameBytes
	}
	return &wsConn{
		conn:         conn,
		br:           rw.Reader,
		maxBytes:     maxBytes,
		readTimeout:  readTimeout,
		writeTimeout: writeTimeout,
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
	fragments := 0
	inFragmented := false
	for {
		if c.readTimeout > 0 {
			_ = c.conn.SetReadDeadline(time.Now().Add(c.readTimeout))
		}
		var h [2]byte
		if _, err := io.ReadFull(c.br, h[:]); err != nil {
			return nil, err
		}
		fin := (h[0] & 0x80) != 0
		rsv := h[0] & 0x70
		opcode := h[0] & 0x0F
		masked := (h[1] & 0x80) != 0
		length := int64(h[1] & 0x7F)
		isControl := (opcode & 0x08) != 0

		if rsv != 0 {
			_ = c.WriteClose(1002, "reserved bits must be zero")
			return nil, fmt.Errorf("ws: non-zero RSV bits 0x%x", rsv)
		}
		if !masked {
			_ = c.WriteClose(1002, "client frames must be masked")
			return nil, fmt.Errorf("ws: unmasked client frame")
		}
		if isControl {
			if opcode != wsOpClose && opcode != wsOpPing && opcode != wsOpPong {
				_ = c.WriteClose(1002, "unsupported opcode")
				return nil, fmt.Errorf("ws: unsupported control opcode %d", opcode)
			}
			if !fin {
				_ = c.WriteClose(1002, "control frames must not be fragmented")
				return nil, fmt.Errorf("ws: fragmented control frame")
			}
			if length > maxWSControlFrameBytes {
				_ = c.WriteClose(1002, "control frame exceeds 125 bytes")
				return nil, fmt.Errorf("ws: control frame payload too large")
			}
		} else {
			switch opcode {
			case wsOpContinuation:
				if !inFragmented {
					_ = c.WriteClose(1002, "unexpected continuation frame")
					return nil, fmt.Errorf("ws: orphan continuation frame")
				}
			case wsOpText, wsOpBinary:
				if inFragmented {
					_ = c.WriteClose(1002, "interleaved data frame during fragmentation")
					return nil, fmt.Errorf("ws: interleaved data frame during fragmentation")
				}
			default:
				_ = c.WriteClose(1002, "unsupported opcode")
				return nil, fmt.Errorf("ws: unsupported opcode %d", opcode)
			}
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
		if !isControl && int64(len(msg))+length > c.maxBytes {
			_ = c.WriteClose(1009, "message too large")
			return nil, ErrWSFrameTooLarge
		}

		var maskKey [4]byte
		if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
			return nil, err
		}

		// Bounded incremental payload allocation (QA-36): cap initial allocation to wsReadChunkBytes
		// and grow only as payload bytes actually arrive over the wire.
		var payload []byte
		if length > 0 {
			initCap := length
			if initCap > wsReadChunkBytes {
				initCap = wsReadChunkBytes
			}
			payload = make([]byte, 0, initCap)
			var chunkBuf [wsReadChunkBytes]byte
			var offset int64
			for offset < length {
				need := length - offset
				if need > wsReadChunkBytes {
					need = wsReadChunkBytes
				}
				chunk := chunkBuf[:need]
				if _, err := io.ReadFull(c.br, chunk); err != nil {
					return nil, err
				}
				for i := range chunk {
					chunk[i] ^= maskKey[(offset+int64(i))&3]
				}
				payload = append(payload, chunk...)
				offset += need
			}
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
		case wsOpText, wsOpBinary:
			fragments++
			if fragments > maxWSFragments {
				_ = c.WriteClose(1009, "too many message fragments")
				return nil, ErrWSFrameTooLarge
			}
			msg = append(msg, payload...)
			if fin {
				return msg, nil
			}
			inFragmented = true
		case wsOpContinuation:
			fragments++
			if fragments > maxWSFragments {
				_ = c.WriteClose(1009, "too many message fragments")
				return nil, ErrWSFrameTooLarge
			}
			msg = append(msg, payload...)
			if fin {
				return msg, nil
			}
		}
	}
}

func (c *wsConn) WriteText(payload []byte) error {
	return c.writeFrame(wsOpText, payload)
}

func (c *wsConn) WritePing(payload []byte) error {
	return c.writeFrame(wsOpPing, payload)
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

	if c.writeTimeout > 0 {
		_ = c.conn.SetWriteDeadline(time.Now().Add(c.writeTimeout))
	}

	var hdrBuf [10]byte
	hdrBuf[0] = 0x80 | opcode
	hdrLen := 2
	n := len(payload)
	switch {
	case n < 126:
		hdrBuf[1] = byte(n)
	case n <= 65535:
		hdrBuf[1] = 126
		binary.BigEndian.PutUint16(hdrBuf[2:4], uint16(n)) // #nosec G115 -- guarded by n <= 65535
		hdrLen = 4
	default:
		hdrBuf[1] = 127
		binary.BigEndian.PutUint64(hdrBuf[2:10], uint64(n)) // #nosec G115 -- non-negative slice length
		hdrLen = 10
	}
	if n == 0 {
		_, err := c.conn.Write(hdrBuf[:hdrLen])
		return err
	}
	if hdrLen+n <= 4096 {
		var frame [4096]byte
		copy(frame[:hdrLen], hdrBuf[:hdrLen])
		copy(frame[hdrLen:hdrLen+n], payload)
		_, err := c.conn.Write(frame[:hdrLen+n])
		return err
	}
	bufs := net.Buffers{hdrBuf[:hdrLen], payload}
	_, err := bufs.WriteTo(c.conn)
	return err
}

func (c *wsConn) Close() error {
	return c.conn.Close()
}
