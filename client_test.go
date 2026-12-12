package tmi

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newIRCListener(t *testing.T) (net.Listener, Config) {
	t.Helper()
	server := httptest.NewTLSServer(nil)
	listener, err := tls.Listen("tcp", "127.0.0.1:0", server.TLS)
	server.Close()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	config := Config{
		Address:   listener.Addr().String(),
		TLSConfig: server.Client().Transport.(*http.Transport).TLSClientConfig,
	}
	return listener, config
}

type ircPeer struct {
	net.Conn
	reader *bufio.Reader
}

func acceptIRC(t *testing.T, listener net.Listener) ircPeer {
	t.Helper()
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return ircPeer{Conn: conn, reader: bufio.NewReader(conn)}
}

func (p ircPeer) readLine(t *testing.T) string {
	t.Helper()
	line, err := p.reader.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(line, "\r\n") {
		t.Fatalf("missing CRLF on %q", line)
	}
	return strings.TrimSuffix(line, "\r\n")
}

func (p ircPeer) write(t *testing.T, data string) {
	t.Helper()
	if _, err := io.WriteString(p.Conn, data); err != nil {
		t.Fatal(err)
	}
}

func (p ircPeer) registration(t *testing.T, config Config) string {
	t.Helper()
	if got := p.readLine(t); got != "CAP REQ :twitch.tv/commands twitch.tv/tags twitch.tv/membership" {
		t.Fatalf("unexpected CAP: %q", got)
	}
	pass, nick := p.readLine(t), p.readLine(t)
	if config.Username == "" {
		if !strings.HasPrefix(pass, "PASS ") || !strings.HasPrefix(nick, "NICK justinfan") {
			t.Fatal("invalid anonymous login")
		}
	} else if pass != "PASS oauth:"+strings.TrimPrefix(config.Token, "oauth:") || nick != "NICK "+strings.ToLower(config.Username) {
		t.Fatal("incorrect PASS or NICK")
	}
	return strings.TrimPrefix(nick, "NICK ")
}

func serverWelcome(nick string) string {
	return ":tmi.twitch.tv CAP * ACK :twitch.tv/commands twitch.tv/tags twitch.tv/membership\r\n:tmi.twitch.tv 001 " + nick + " :Welcome\r\n"
}

type connectResult struct {
	client *Client
	err    error
}

func startConnect(ctx context.Context, config Config) <-chan connectResult {
	done := make(chan connectResult, 1)
	go func() {
		client, err := Connect(ctx, config)
		done <- connectResult{client: client, err: err}
	}()
	return done
}

func connectClient(t *testing.T, listener net.Listener, config Config) (*Client, ircPeer) {
	t.Helper()
	done := startConnect(t.Context(), config)
	peer := acceptIRC(t, listener)
	nick := peer.registration(t, config)
	peer.write(t, serverWelcome(nick))
	result := <-done
	if result.err != nil {
		t.Fatal(result.err)
	}
	t.Cleanup(func() { _ = result.client.Close() })
	return result.client, peer
}

func TestClientCommands(t *testing.T) {
	listener, config := newIRCListener(t)
	config.Username, config.Token = "RyanPotat", "oauth:test-token"
	client, peer := connectClient(t, listener, config)
	ctx := t.Context()

	for _, tc := range []struct {
		want string
		err  error
	}{
		{"JOIN #potatbotat,#ryanpotat", client.Join(ctx, "PotatBotat", "#ryanpotat")},
		{"PRIVMSG #potatbotat :hi", client.Privmsg(ctx, "#potatbotat", "hi")},
		{"@reply-parent-msg-id=abc PRIVMSG #potatbotat :hi", client.Reply(ctx, "potatbotat", "abc", "hi")},
		{"@reply-parent-msg-id=abc;client-nonce=def PRIVMSG #potatbotat :hi", client.Send(ctx, OutgoingMessage{Channel: "potatbotat", Text: "hi", ReplyParentID: "abc", ClientNonce: "def"})},
		{`@client-nonce=one\:two\sthree PRIVMSG #potatbotat :hi`, client.Send(ctx, OutgoingMessage{Channel: "potatbotat", Text: "hi", ClientNonce: "one;two three"})},
		{"PING :probe", client.Ping(ctx, "probe")},
		{"PONG :server", client.Pong(ctx, "server")},
		{"PART #potatbotat", client.Part(ctx, "#potatbotat")},
		{"PING", client.SendRaw(ctx, "PING\r\n")},
	} {
		if tc.err != nil {
			t.Fatal(tc.err)
		}
		if got := peer.readLine(t); got != tc.want {
			t.Fatalf("got %q, want %q", got, tc.want)
		}
	}

	for _, err := range []error{
		client.Join(ctx, "potatbotat,invalid"),
		client.Part(ctx, "a b"),
		client.Privmsg(ctx, "#potatbotat", "hi\r\n"),
		client.Pong(ctx, "hi\r\nJOIN #ryanpotat"),
		client.SendRaw(ctx, "QUIT\r\nJOIN #ryanpotat"),
	} {
		if err == nil {
			t.Error("invalid command accepted")
		}
	}
}

func TestClientReadMessage(t *testing.T) {
	listener, config := newIRCListener(t)
	client, peer := connectClient(t, listener, config)
	peer.write(t, "@display-name=9xpi;room-id=865895441;user-id=509844459 :9xpi!9xpi@9xpi.tmi.twitch.tv PRIVMSG #potatbotat :first\r\n"+
		"PING :payload\r\nEXTENSION :new\r\nPRIVMSG #potatbotat\r\n")
	message, err := client.ReadMessage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	chat, ok := message.(*Privmsg)
	if !ok || chat.Sender.Login != "9xpi" || chat.Sender.ID != "509844459" || chat.ChannelID != "865895441" || string(chat.Text) != "first" {
		t.Fatalf("unexpected chat message: %#v", message)
	}
	first := chat.IRC().Clone()
	second, err := client.ReadIRCMessage(t.Context())
	if err != nil || second.Command != "PING" || string(second.Text) != "payload" {
		t.Fatalf("second message = %q, %v", second.Raw, err)
	}
	message, err = client.ReadMessage(t.Context())
	unknown, ok := message.(IRCMessage)
	if err != nil || !ok || unknown.Command != "EXTENSION" {
		t.Fatalf("unknown command = %#v, %v", message, err)
	}
	message, err = client.ReadMessage(t.Context())
	if message != nil || !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("malformed PRIVMSG = %#v, %v", message, err)
	}

	// Interrupt in the middle of a line and finish that line on the next read.
	peer.write(t, "@display-name=JOixio;room-id=865895441;user-id=275204234 :joixio!joixio@joixio.tmi.twitch.tv PRIVMSG #potatbotat :sec")
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err = client.ReadMessage(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("partial read: %v", err)
	}
	peer.write(t, "ond\r\n")
	second, err = client.ReadIRCMessage(t.Context())
	if err != nil || string(second.Text) != "second" || string(first.Text) != "first" {
		t.Fatalf("messages after reuse = %q, %q, %v", first.Text, second.Text, err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := client.ReadMessage(t.Context())
		done <- err
	}()
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatal("ReadMessage succeeded after Close")
	}
}

func TestClientRegistration(t *testing.T) {
	listener, config := newIRCListener(t)
	config.Username, config.Token = "joixio", "test-token"
	done := startConnect(t.Context(), config)
	peer := acceptIRC(t, listener)
	peer.registration(t, config)
	peer.write(t, "PING server\r\n")
	if got := peer.readLine(t); got != "PONG :server" {
		t.Fatalf("registration PING response = %q", got)
	}
	peer.write(t, ":tmi.twitch.tv NOTICE * :Login authentication failed\r\n")
	if result := <-done; !errors.Is(result.err, ErrLogin) {
		t.Fatalf("bad login: %v", result.err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	done = startConnect(ctx, config)
	peer = acceptIRC(t, listener)
	peer.registration(t, config)
	peer.write(t, ":tmi.twitch.tv CAP * ACK :twitch.tv/commands twitch.tv/tags twitch.tv/membership\r\n")
	if result := <-done; !errors.Is(result.err, context.DeadlineExceeded) {
		t.Fatalf("missing welcome: %v", result.err)
	}

	config.Token = "secret\r\nNICK injected"
	if _, err := Connect(t.Context(), config); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatal("invalid token should be rejected without echoing the token")
	}
}

func TestClientCapabilityNegotiation(t *testing.T) {
	listener, config := newIRCListener(t)
	for _, reply := range []string{"CAP * NAK :twitch.tv/membership", "CAP * ACK :twitch.tv/commands"} {
		done := startConnect(t.Context(), config)
		peer := acceptIRC(t, listener)
		peer.registration(t, config)
		peer.write(t, reply+"\r\n")
		if result := <-done; !errors.Is(result.err, errCapabilities) {
			t.Fatalf("%q: got %v", reply, result.err)
		}
	}

	config.Username, config.Token = "RyanPotat", "test-token"
	done := startConnect(t.Context(), config)
	peer := acceptIRC(t, listener)
	peer.registration(t, config)
	peer.write(t, ":tmi.twitch.tv 001 ryanpotat :Welcome\r\n@display-name=RyanPotat;user-id=457260003 GLOBALUSERSTATE\r\n"+
		":tmi.twitch.tv CAP * ACK :twitch.tv/commands twitch.tv/tags twitch.tv/membership\r\nPING :after\r\n")
	result := <-done
	if result.err != nil {
		t.Fatal(result.err)
	}
	t.Cleanup(func() { _ = result.client.Close() })
	for _, command := range []string{"GLOBALUSERSTATE", "PING"} {
		msg, err := result.client.ReadIRCMessage(t.Context())
		if err != nil || msg.Command != command {
			t.Fatalf("wanted %s, got %s, %v", command, msg.Command, err)
		}
	}
}

func TestClientReconnect(t *testing.T) {
	listener, config := newIRCListener(t)
	client, oldPeer := connectClient(t, listener, config)
	done := make(chan error, 1)
	go func() { done <- client.Reconnect(t.Context()) }()
	fresh := acceptIRC(t, listener)
	nick := fresh.registration(t, config)
	fresh.write(t, serverWelcome(nick)+"PING :new\r\n")
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := oldPeer.reader.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("old connection is still open: %v", err)
	}
	msg, err := client.ReadIRCMessage(t.Context())
	if err != nil || string(msg.Text) != "new" {
		t.Fatalf("reconnected read = %q, %v", msg.Text, err)
	}

	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if err := client.Reconnect(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("canceling reconnect backoff: %v", err)
	}
	if err := client.Ping(t.Context(), "still-connected"); err != nil {
		t.Fatal("failed reconnect lost the active connection:", err)
	}
	if got := fresh.readLine(t); got != "PING :still-connected" {
		t.Fatalf("unexpected ping: %q", got)
	}
}
