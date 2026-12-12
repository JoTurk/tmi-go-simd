package tmi

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"strconv"
	"strings"
	"time"
)

// ErrLogin indicates that the server rejected registration.
var ErrLogin = errors.New("tmi: login rejected")

var errCapabilities = errors.New("tmi: server did not grant all requested Twitch IRC capabilities")

// Connect opens a TLS connection, requests Twitch capabilities, and waits for registration.
func Connect(ctx context.Context, config Config) (*Client, error) {
	if config.Username == "" && config.Token == "" {
		config.Username = "justinfan" + strconv.Itoa(10000+rand.IntN(90000)) //nolint:gosec
		config.Token = "just_a_lil_guy"
	}
	config.Token = strings.TrimPrefix(config.Token, "oauth:")
	if !validLogin(config.Username) || config.Token == "" || strings.ContainsAny(config.Token, " \t\r\n\x00") {
		return nil, errors.New("tmi: expected a Twitch username and OAuth token")
	}

	config.Username = strings.ToLower(config.Username)
	if config.Address == "" {
		config.Address = "irc.chat.twitch.tv:6697"
	}

	conn, err := config.connect(ctx)
	if err != nil {
		return nil, err
	}
	done, cancel := context.WithCancel(context.Background())
	return &Client{config: config, done: done, cancel: cancel, conn: conn}, nil
}

func (config Config) connect(ctx context.Context) (*ircConn, error) {
	const connectTimeout = 10 * time.Second
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	dialer := tls.Dialer{Config: config.TLSConfig}
	socket, err := dialer.DialContext(ctx, "tcp", config.Address)
	if err != nil {
		return nil, fmt.Errorf("tmi: connect: %w", err)
	}
	conn := &ircConn{Conn: socket, reader: bufio.NewReaderSize(socket, maxLineSize), writing: make(chan struct{}, 1)}
	if err := conn.register(ctx, config); err != nil {
		_ = socket.Close()
		return nil, fmt.Errorf("tmi: register: %w", err)
	}
	return conn, nil
}

func (conn *ircConn) register(ctx context.Context, config Config) error {
	const capabilities = "twitch.tv/commands twitch.tv/tags twitch.tv/membership"
	err := conn.write(ctx, "CAP REQ :"+capabilities+"\r\nPASS oauth:"+config.Token+"\r\nNICK "+config.Username+"\r\n")
	if err != nil {
		return err
	}

	requested := make(map[string]bool)
	for capability := range strings.FieldsSeq(capabilities) {
		requested[capability] = true
	}
	welcomed := false
	queuedBytes := 0
	for len(requested) > 0 || !welcomed {
		msg, err := conn.readLine(ctx)
		if err != nil {
			return err
		}
		switch msg.Command {
		case "CAP":
			fields := bytes.Fields(msg.Params)
			if len(fields) >= 2 {
				switch string(fields[1]) {
				case "ACK":
					for capability := range bytes.FieldsSeq(msg.Text) {
						delete(requested, string(capability))
					}
					if len(requested) > 0 {
						return errCapabilities
					}
				case "NAK":
					return errCapabilities
				}
			}
		case "001":
			welcomed = true
		case "ERROR", "464":
			return ErrLogin
		case "PING":
			nonce := msg.Text
			if nonce == nil {
				nonce = msg.Params
			}
			if err := conn.write(ctx, pingLine("PONG", string(nonce))+"\r\n"); err != nil {
				return err
			}
		default:
			if msg.Command == "NOTICE" && !welcomed {
				return ErrLogin
			}
			queuedBytes += len(msg.Raw) + 2
			if queuedBytes > maxLineSize {
				return errors.New("tmi: too much IRC data before registration completed")
			}
			conn.pending = append(conn.pending, msg.Clone())
		}
	}
	return nil
}

func (c *Client) connection() (*ircConn, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil, net.ErrClosed
	}
	return c.conn, nil
}

// ReadMessage reads and decodes the next Twitch message.
func (c *Client) ReadMessage(ctx context.Context) (Message, error) {
	raw, err := c.ReadIRCMessage(ctx)
	if err != nil {
		return nil, err
	}
	return raw.Decode()
}

// ReadIRCMessage reads the next IRC line with its raw tags and parameters.
func (c *Client) ReadIRCMessage(ctx context.Context) (IRCMessage, error) {
	conn, err := c.connection()
	if err != nil {
		return IRCMessage{}, err
	}
	if len(conn.pending) > 0 {
		if err := ctx.Err(); err != nil {
			return IRCMessage{}, err
		}
		msg := conn.pending[0]
		conn.pending = conn.pending[1:]
		return msg, nil
	}
	return conn.readLine(ctx)
}

// Reconnect replaces the current connection after successful registration.
func (c *Client) Reconnect(ctx context.Context) error {
	old, err := c.connection()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(c.done, cancel)
	defer stop()

	delay := time.Second
	const maxAttempts = 8
	for i := range maxAttempts {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			delay = min(delay*2, 12*time.Second)
		}
		var fresh *ircConn
		fresh, err = c.config.connect(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, ErrLogin) || errors.Is(err, errCapabilities) {
				return err
			}
			continue
		}

		c.mu.Lock()
		current := c.conn
		if current == old {
			c.conn = fresh
		}
		c.mu.Unlock()
		if current == old {
			_ = old.Close()
		} else {
			_ = fresh.Close()
			if current == nil {
				return net.ErrClosed
			}
		}
		return nil
	}
	return err
}

// Close closes the client and interrupts pending reads, writes, and reconnects.
func (c *Client) Close() error {
	c.mu.Lock()
	conn := c.conn
	c.conn = nil
	c.mu.Unlock()
	if conn == nil {
		return nil
	}
	c.cancel()
	err := conn.Close()
	if errors.Is(err, net.ErrClosed) {
		return nil
	}
	return err
}
