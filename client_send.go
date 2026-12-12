package tmi

import (
	"context"
	"errors"
	"strings"
)

// SendRaw sends a single IRC line, adding CRLF if needed.
func (c *Client) SendRaw(ctx context.Context, line string) error {
	line = strings.TrimSuffix(line, "\r\n")
	return c.sendLine(ctx, line)
}

func (c *Client) sendLine(ctx context.Context, line string) error {
	if line == "" || strings.ContainsAny(line, "\r\n\x00") {
		return errors.New("tmi: expected a single IRC line")
	}
	conn, err := c.connection()
	if err != nil {
		return err
	}
	return conn.write(ctx, line+"\r\n")
}

// Join joins one or more Twitch channels. The leading # is optional.
func (c *Client) Join(ctx context.Context, channels ...string) error {
	return c.sendChannels(ctx, "JOIN", channels)
}

// Part leaves one or more Twitch channels. The leading # is optional.
func (c *Client) Part(ctx context.Context, channels ...string) error {
	return c.sendChannels(ctx, "PART", channels)
}

func (c *Client) sendChannels(ctx context.Context, command string, channels []string) error {
	if len(channels) == 0 {
		return errors.New("tmi: expected a channel")
	}
	var line strings.Builder
	line.WriteString(command + " ")
	for i, channel := range channels {
		name, err := channelName(channel)
		if err != nil {
			return err
		}
		if i > 0 {
			line.WriteByte(',')
		}
		line.WriteString(name)
	}
	return c.sendLine(ctx, line.String())
}

func validLogin(name string) bool {
	if name == "" {
		return false
	}
	for _, c := range name {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
}

func channelName(channel string) (string, error) {
	name := strings.TrimPrefix(channel, "#")
	if !validLogin(name) {
		return "", errors.New("tmi: invalid Twitch channel name")
	}
	return "#" + strings.ToLower(name), nil
}

var tagEscaper = strings.NewReplacer(`\`, `\\`, ";", `\:`, " ", `\s`, "\r", `\r`, "\n", `\n`)

// Send sends a PRIVMSG with optional reply and client nonce tags.
func (c *Client) Send(ctx context.Context, msg OutgoingMessage) error {
	channel, err := channelName(msg.Channel)
	if err != nil {
		return err
	}
	if msg.Text == "" {
		return errors.New("tmi: expected message text")
	}
	var tags []string
	if msg.ReplyParentID != "" {
		tags = append(tags, "reply-parent-msg-id="+tagEscaper.Replace(msg.ReplyParentID))
	}
	if msg.ClientNonce != "" {
		tags = append(tags, "client-nonce="+tagEscaper.Replace(msg.ClientNonce))
	}
	prefix := ""
	if len(tags) != 0 {
		prefix = "@" + strings.Join(tags, ";") + " "
	}
	return c.sendLine(ctx, prefix+"PRIVMSG "+channel+" :"+msg.Text)
}

// Privmsg sends text to a channel.
func (c *Client) Privmsg(ctx context.Context, channel, text string) error {
	return c.Send(ctx, OutgoingMessage{Channel: channel, Text: text})
}

// Reply sends text as a reply to the message with the given ID.
func (c *Client) Reply(ctx context.Context, channel, parentID, text string) error {
	if parentID == "" {
		return errors.New("tmi: expected a parent message ID")
	}
	return c.Send(ctx, OutgoingMessage{Channel: channel, Text: text, ReplyParentID: parentID})
}

func pingLine(command, nonce string) string {
	if nonce == "" {
		return command
	}
	return command + " :" + nonce
}

// Ping sends an IRC PING with an optional nonce.
func (c *Client) Ping(ctx context.Context, nonce string) error {
	return c.sendLine(ctx, pingLine("PING", nonce))
}

// Pong responds to an IRC PING with its payload.
func (c *Client) Pong(ctx context.Context, nonce string) error {
	return c.sendLine(ctx, pingLine("PONG", nonce))
}
