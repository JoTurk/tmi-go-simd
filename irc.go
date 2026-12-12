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
func ParseIRCMessage(line []byte) (msg IRCMessage, err error) {
	if n := len(line); n > 0 && line[n-1] == '\n' {
		if n > 1 && line[n-2] == '\r' {
			n--
		}
		line = line[:n-1]
	}
	start := checkLine(line)
	if start < 0 {
		return IRCMessage{}, ErrInvalidMessage
	}
	line = slices.Clip(line)
	msg.Raw = line
	if len(line) > 0 && line[0] == '@' {
		if start < 3 {
			return IRCMessage{}, ErrInvalidMessage
		}
		msg.tags, line = line[1:start-1:start-1], line[start:]
		for len(line) > 0 && line[0] == ' ' {
			line = line[1:]
		}
	}
	if len(line) > 0 && line[0] == ':' {
		if parseChannelMessage(line, &msg) {
			return msg, nil
		}
		var prefix []byte
		prefix, line = cutWord(line[1:])
		if len(prefix) == 0 {
			return IRCMessage{}, ErrInvalidMessage
		}
		parsePrefix(prefix, &msg.Prefix)
	}

	command, params := cutWord(line)
	msg.Command = commonCommand(command)
	if msg.Command == "" {
		if !validCommand(command) {
			return IRCMessage{}, ErrInvalidMessage
		}
		msg.Command = string(command)
	}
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
	i := bytes.IndexByte(line, ' ')
	if i < 0 {
		return slices.Clip(line), nil
	}
	j := i + 1
	for j < len(line) && line[j] == ' ' {
		j++
	}
	return line[:i:i], line[j:]
}

func parsePrefix(prefix []byte, dest *Prefix) {
	at := bytes.IndexByte(prefix, '@')
	if at < 0 {
		dest.Host = prefix
		return
	}
	dest.Host = prefix[at+1:]
	bang := bytes.IndexByte(prefix[:at], '!')
	if bang < 0 {
		dest.Nick = prefix[:at]
		return
	}
	dest.Nick = prefix[:bang]
	dest.User = prefix[bang+1 : at]
}

func commonCommand(command []byte) string {
	switch string(command) {
	case "PRIVMSG":
		return "PRIVMSG"
	case "NOTICE":
		return "NOTICE"
	case "CLEARCHAT":
		return "CLEARCHAT"
	case "CLEARMSG":
		return "CLEARMSG"
	case "USERNOTICE":
		return "USERNOTICE"
	}
	return ""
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

// Return the offset after the first space, 0 if absent, or -1 for invalid input.
func checkScalar(line []byte) int {
	if containsInvalidByte(line) {
		return -1
	}
	return bytes.IndexByte(line, ' ') + 1
}

func containsInvalidByte(line []byte) bool {
	return bytes.IndexByte(line, 0) >= 0 || bytes.IndexByte(line, '\r') >= 0 || bytes.IndexByte(line, '\n') >= 0
}
