package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
)

// ServeStdio serves newline-delimited JSON-RPC 2.0 over r and w with zero non-JSON stdout contamination.
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	var writeMu sync.Mutex
	writeLine := func(b []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		if _, err := w.Write(b); err != nil {
			return err
		}
		_, err := w.Write([]byte("\n"))
		return err
	}

	subID, subCh := s.Subscribe()
	defer s.Unsubscribe(subID)

	done := make(chan struct{})
	defer close(done)

	go func() {
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case notif, ok := <-subCh:
				if !ok {
					return
				}
				if raw, err := json.Marshal(notif); err == nil {
					if wErr := writeLine(raw); wErr != nil {
						return
					}
				}
			}
		}
	}()

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), MaxRPCFrameBytes)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		resp := s.HandleRawJSON(ctx, []byte(line))
		if err := writeLine(resp); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
