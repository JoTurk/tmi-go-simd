package tmi

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"time"
)

const maxLineSize = 64 * 1024

type ircConn struct {
	net.Conn
	reader  *bufio.Reader
	partial []byte
	pending []IRCMessage
	writing chan struct{}
}

// interruptOnCancel wakes a blocked socket operation without disturbing the other
// direction.
func interruptOnCancel(ctx context.Context, setDeadline func(time.Time) error) func() {
	if ctx.Done() == nil {
		return func() {}
	}
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = setDeadline(time.Now())
		close(done)
	})
	return func() {
		if !stop() {
			<-done
			_ = setDeadline(time.Time{})
		}
	}
}

func (conn *ircConn) readLine(ctx context.Context) (IRCMessage, error) {
	if err := ctx.Err(); err != nil {
		return IRCMessage{}, err
	}
	stop := interruptOnCancel(ctx, conn.SetReadDeadline)
	line, err := conn.reader.ReadSlice('\n')
	stop()
	if errors.Is(err, bufio.ErrBufferFull) || len(line)+len(conn.partial) > maxLineSize {
		_ = conn.Close()
		return IRCMessage{}, errors.New("tmi: IRC line exceeds 64 KiB")
	}
	if err != nil {
		if ctx.Err() != nil {
			conn.partial = append(conn.partial, line...)
			return IRCMessage{}, ctx.Err()
		}
		if errors.Is(err, io.EOF) && len(line)+len(conn.partial) > 0 {
			return IRCMessage{}, io.ErrUnexpectedEOF
		}
		return IRCMessage{}, err
	}
	if len(conn.partial) > 0 {
		line = append(conn.partial, line...)
		conn.partial = nil
	}
	return ParseIRCMessage(line)
}

func (conn *ircConn) write(ctx context.Context, data string) error {
	select {
	case conn.writing <- struct{}{}:
		defer func() { <-conn.writing }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	stop := interruptOnCancel(ctx, conn.SetWriteDeadline)
	_, err := io.WriteString(conn.Conn, data)
	stop()
	if err != nil {
		_ = conn.Close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return err
}
