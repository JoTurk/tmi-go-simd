// Package tmi connects to Twitch IRC and parses chat messages from a shared buffer.
package tmi

import (
	"bytes"
	"errors"
	"iter"
	"slices"
	"strings"
)

// ErrInvalidMessage indicates that a message is malformed or missing required fields.
var ErrInvalidMessage = errors.New("tmi: invalid IRC message")

// ParseIRCMessage parses a single Twitch IRC line, optionally terminated by LF or CRLF.
// The message borrows line. It remains valid until line is modified.
func ParseIRCMessage(line []byte) (IRCMessage, error) {
	if before, ok := bytes.CutSuffix(line, []byte("\n")); ok {
		line = bytes.TrimSuffix(before, []byte("\r"))
	}
	if bytes.ContainsAny(line, "\r\n\x00") {
		return IRCMessage{}, ErrInvalidMessage
	}
	line = slices.Clip(line)
	msg := IRCMessage{Raw: line}
	if len(line) > 0 && line[0] == '@' {
		msg.tags, line = cutWord(line[1:])
		if len(msg.tags) == 0 {
			return IRCMessage{}, ErrInvalidMessage
		}
	}
	if len(line) > 0 && line[0] == ':' {
		var prefix []byte
		prefix, line = cutWord(line[1:])
		if len(prefix) == 0 {
			return IRCMessage{}, ErrInvalidMessage
		}
		msg.Prefix = parsePrefix(prefix)
	}

	command, params := cutWord(line)
	if !validCommand(command) {
		return IRCMessage{}, ErrInvalidMessage
	}
	msg.Command = string(command)
	if len(params) > 0 && params[0] == '#' {
		msg.Channel, params = cutWord(params)
	}
	if len(params) == 0 {
		return msg, nil
	}
	msg.Params = params
	if params[0] == ':' {
		msg.Text = params[1:]
	} else if _, text, ok := bytes.Cut(params, []byte(" :")); ok {
		msg.Text = text
	}

	// NAMES replies put the channel after the recipient and an optional visibility marker.
	if msg.Command == "353" || msg.Command == "366" {
		_, rest := cutWord(params)
		if msg.Command == "353" {
			_, rest = cutWord(rest)
		}
		if len(rest) > 0 && rest[0] == '#' {
			msg.Channel, _ = cutWord(rest)
		}
	}
	return msg, nil
}

func cutWord(line []byte) (word, rest []byte) {
	word, rest, _ = bytes.Cut(line, []byte(" "))
	return slices.Clip(word), bytes.TrimLeft(rest, " ")
}

func validCommand(command []byte) bool {
	if len(command) == 0 {
		return false
	}
	if command[0] >= '0' && command[0] <= '9' {
		return len(command) == 3 && command[1] >= '0' && command[1] <= '9' && command[2] >= '0' && command[2] <= '9'
	}
	for _, c := range command {
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			return false
		}
	}
	return true
}

func parsePrefix(prefix []byte) Prefix {
	sender, host, ok := bytes.Cut(prefix, []byte("@"))
	if !ok {
		return Prefix{Host: prefix}
	}
	nick, user, _ := bytes.Cut(sender, []byte("!"))
	return Prefix{Nick: nick, User: user, Host: host}
}

// Tags iterates over the tags in wire order. Keys and escaped values borrow the message.
func (m IRCMessage) Tags() iter.Seq2[[]byte, []byte] {
	return func(yield func([]byte, []byte) bool) {
		for tag := range bytes.SplitSeq(m.tags, []byte(";")) {
			key, value, _ := bytes.Cut(tag, []byte("="))
			if len(key) > 0 && !yield(key, value) {
				return
			}
		}
	}
}

// Tag looks up a tag by its wire name and returns its escaped value.
// The boolean distinguishes a missing tag from one with an empty value.
func (m IRCMessage) Tag(key string) ([]byte, bool) {
	for name, value := range m.Tags() {
		if string(name) == key {
			return value, true
		}
	}
	return nil, false
}

// Clone copies the raw line and returns a message backed by that copy.
func (m IRCMessage) Clone() IRCMessage {
	msg, _ := ParseIRCMessage(bytes.Clone(m.Raw))
	return msg
}

// UnescapeTag decodes Twitch IRC tag escapes, including its U+2E1D comma.
func UnescapeTag(value []byte) string {
	var out strings.Builder
	out.Grow(len(value))
	escaped := false
	for _, r := range string(value) {
		if escaped {
			switch r {
			case ':':
				r = ';'
			case 's':
				r = ' '
			case 'r':
				r = '\r'
			case 'n':
				r = '\n'
			}
			escaped = false
		} else if r == '\\' {
			escaped = true
			continue
		}
		if r == '⸝' {
			r = ','
		}
		out.WriteRune(r)
	}
	return out.String()
}
