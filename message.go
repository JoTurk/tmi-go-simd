package tmi

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (m IRCMessage) IRC() IRCMessage {
	return m
}

// ParseMessage decodes a single Twitch IRC line into a message, such as a
// *Privmsg or *Ping.
func ParseMessage(line []byte) (Message, error) {
	m, err := ParseIRCMessage(line)
	if err != nil {
		return nil, err
	}
	return m.Decode()
}

// Decode interprets the IRC message as a Twitch event.
func (m IRCMessage) Decode() (Message, error) {
	if len(m.Channel) == 0 {
		switch m.Command {
		case "PRIVMSG", "JOIN", "PART", "CLEARCHAT", "CLEARMSG", "ROOMSTATE", "USERSTATE", "USERNOTICE":
			return nil, fmt.Errorf("%w: %s requires a channel", ErrInvalidMessage, m.Command)
		}
	}

	switch m.Command {
	case "PRIVMSG":
		text := m.Text
		if text == nil {
			text = m.Params
		}
		if text == nil || len(m.Prefix.Nick) == 0 {
			return nil, fmt.Errorf("%w: PRIVMSG requires a sender and text", ErrInvalidMessage)
		}
		return parsePrivmsg(m, text), nil
	case "USERNOTICE":
		return parseUserNotice(m)
	case "JOIN", "PART":
		if len(m.Prefix.Nick) == 0 {
			return nil, fmt.Errorf("%w: %s requires a sender", ErrInvalidMessage, m.Command)
		}
		info := Join{IRCMessage: m, Login: string(m.Prefix.Nick)}
		if m.Command == "JOIN" {
			return &info, nil
		}
		return (*Part)(&info), nil
	case "PING", "PONG":
		nonce := m.Text
		if nonce == nil {
			nonce = m.Params
		}
		info := Ping{IRCMessage: m, Nonce: string(nonce)}
		if m.Command == "PING" {
			return &info, nil
		}
		return (*Pong)(&info), nil
	case "NOTICE":
		if m.Text == nil {
			return nil, fmt.Errorf("%w: NOTICE requires message text", ErrInvalidMessage)
		}
		id, _ := m.Tag("msg-id")
		return &Notice{IRCMessage: m, MsgID: UnescapeTag(id)}, nil
	case "RECONNECT":
		return &Reconnect{IRCMessage: m}, nil
	case "WHISPER":
		target, _, ok := bytes.Cut(m.Params, []byte(" "))
		if !ok || len(target) == 0 || target[0] == ':' || m.Text == nil || len(m.Prefix.Nick) == 0 {
			return nil, fmt.Errorf("%w: WHISPER requires a sender, recipient, and text", ErrInvalidMessage)
		}
		tags := indexTags(m.tags)
		return &Whisper{
			IRCMessage: m,
			Recipient:  string(target),
			Sender:     tags.user(m.Prefix.Nick),
			Badges:     tags.badges(),
			Color:      tags.string("color"),
			Emotes:     tags.string("emotes"),
			ID:         tags.string("message-id"),
			ThreadID:   tags.string("thread-id"),
		}, nil
	case "CLEARCHAT":
		return parseClearChat(m)
	case "CLEARMSG":
		if m.Text == nil {
			return nil, fmt.Errorf("%w: CLEARMSG requires message text", ErrInvalidMessage)
		}
		tags := indexTags(m.tags)
		text, action := messageText(m.Text)
		return &ClearMsg{
			IRCMessage:      m,
			ChannelID:       tags.string("room-id"),
			SenderLogin:     tags.string("login"),
			TargetMessageID: tags.string("target-msg-id"),
			Text:            text,
			IsAction:        action,
			Timestamp:       tags.timestamp(),
		}, nil
	case "ROOMSTATE":
		tags := indexTags(m.tags)
		return &RoomState{
			IRCMessage:    m,
			ChannelID:     tags.string("room-id"),
			EmoteOnly:     tags.bool("emote-only"),
			SubsOnly:      tags.bool("subs-only"),
			UniqueChat:    tags.bool("r9k"),
			FollowersOnly: tags.int("followers-only"),
			Slow:          tags.seconds("slow"),
		}, nil
	case "USERSTATE", "GLOBALUSERSTATE":
		tags := indexTags(m.tags)
		info := UserState{
			IRCMessage: m,
			User:       tags.user(m.Prefix.Nick),
			Badges:     tags.badges(),
			Color:      tags.string("color"),
		}
		if sets := tags.string("emote-sets"); sets != "" {
			info.EmoteSets = strings.Split(sets, ",")
		}
		if m.Command == "USERSTATE" {
			return &info, nil
		}
		return (*GlobalUserState)(&info), nil
	default:
		return m, nil
	}
}

const (
	ClearAll ClearChatAction = iota
	BanUser
	TimeoutUser
)

func parseClearChat(m IRCMessage) (Message, error) {
	tags := indexTags(m.tags)
	event := &ClearChat{
		IRCMessage:  m,
		ChannelID:   tags.string("room-id"),
		TargetID:    tags.string("target-user-id"),
		TargetLogin: string(m.Text),
		Timestamp:   tags.timestamp(),
	}
	if event.TargetLogin != "" {
		event.Action = BanUser
	}
	if _, ok := tags.get("ban-duration"); ok {
		duration := tags.seconds("ban-duration")
		if duration == nil || event.TargetLogin == "" {
			return nil, fmt.Errorf("%w: invalid CLEARCHAT timeout", ErrInvalidMessage)
		}
		event.Action = TimeoutUser
		event.Duration = *duration
	}
	return event, nil
}

func (tags *tagIndex) string(key string) string {
	value, _ := tags.get(key)
	return UnescapeTag(value)
}

func (tags *tagIndex) uint(key string) uint64 {
	value, _ := tags.get(key)
	n, err := strconv.ParseUint(string(value), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func (tags *tagIndex) int(key string) *int {
	raw, ok := tags.get(key)
	if !ok {
		return nil
	}
	n, err := strconv.ParseInt(string(raw), 10, 32)
	if err != nil {
		return nil
	}
	value := int(n)
	return &value
}

func (tags *tagIndex) bool(key string) *bool {
	raw, _ := tags.get(key)
	if len(raw) != 1 || (raw[0] != '0' && raw[0] != '1') {
		return nil
	}
	value := raw[0] == '1'
	return &value
}

func (tags *tagIndex) seconds(key string) *time.Duration {
	n := tags.int(key)
	if n == nil || *n < 0 {
		return nil
	}
	value := time.Duration(*n) * time.Second
	return &value
}

func (tags *tagIndex) user(nick []byte) User {
	login := tags.string("login")
	if login == "" {
		login = string(nick)
	}
	return User{ID: tags.string("user-id"), Login: login, DisplayName: tags.string("display-name")}
}

func (tags *tagIndex) timestamp() time.Time {
	raw, _ := tags.get("tmi-sent-ts")
	ms, err := strconv.ParseInt(string(raw), 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

func (tags *tagIndex) badges() []Badge {
	raw, _ := tags.get("badges")
	if len(raw) == 0 {
		return nil
	}
	extra, _ := tags.get("badge-info")
	var badges []Badge
	for pair := range bytes.SplitSeq(raw, []byte(",")) {
		name, version, ok := bytes.Cut(pair, []byte("/"))
		if !ok || len(name) == 0 {
			continue
		}
		badge := Badge{Name: string(name), Version: string(version)}
		for info := range bytes.SplitSeq(extra, []byte(",")) {
			key, value, found := bytes.Cut(info, []byte("/"))
			if found && bytes.Equal(key, name) {
				badge.Info = string(value)
				break
			}
		}
		badges = append(badges, badge)
	}
	return badges
}

func messageText(text []byte) ([]byte, bool) {
	action, ok := bytes.CutPrefix(text, []byte("\x01ACTION "))
	if ok {
		if body, ok := bytes.CutSuffix(action, []byte("\x01")); ok {
			return body, true
		}
	}
	return text, false
}
