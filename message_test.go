package tmi_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	tmi "github.com/joturk/tmi-go-simd"
)

func typed(t *testing.T, line string) tmi.Message {
	t.Helper()
	message, err := tmi.ParseMessage([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	if string(message.IRC().Raw) != line {
		t.Fatalf("IRC() lost original line: %q", message.IRC().Raw)
	}
	return message
}

func TestTypedPrivmsg(t *testing.T) {
	const line = "@id=123;room-id=865895441;display-name=RyanPotat;user-id=457260003;" +
		"color=#abcdef;badges=moderator/1,subscriber/24;badge-info=subscriber/31;bits=25;tmi-sent-ts=1750000000456;" +
		"reply-parent-msg-id=x;reply-parent-msg-body=hi\\sfriend;" +
		"reply-parent-user-login=joixio;reply-parent-user-id=275204234;reply-parent-display-name=JOixio;" +
		"custom-reward-id=gift;pinned-chat-paid-amount=500;pinned-chat-paid-exponent=2;" +
		"pinned-chat-paid-level=ONE;pinned-chat-paid-currency=USD;pinned-chat-paid-is-system-message=1 " +
		":ryanpotat!ryanpotat@ryanpotat.tmi.twitch.tv PRIVMSG #potatbotat :\x01ACTION waves\x01"
	msg := typed(t, line).(*tmi.Privmsg)
	sender := tmi.User{ID: "457260003", Login: "ryanpotat", DisplayName: "RyanPotat"}
	if msg.ID != "123" || msg.ChannelID != "865895441" || string(msg.Channel) != "#potatbotat" || msg.Sender != sender {
		t.Fatalf("wrong chat identity: %+v", msg)
	}
	if !msg.IsAction || string(msg.Text) != "waves" || string(msg.IRC().Text) != "\x01ACTION waves\x01" {
		t.Fatalf("wrong action text: %q (raw %q)", msg.Text, msg.IRC().Text)
	}
	if msg.Color != "#abcdef" || msg.Bits != 25 || msg.CustomRewardID != "gift" || len(msg.Badges) != 2 || msg.Badges[1] != (tmi.Badge{Name: "subscriber", Version: "24", Info: "31"}) {
		t.Fatalf("wrong chat metadata: %+v", msg)
	}
	replySender := tmi.User{ID: "275204234", Login: "joixio", DisplayName: "JOixio"}
	if msg.Timestamp.UnixMilli() != 1750000000456 || msg.ReplyTo == nil || msg.ReplyTo.MessageID != "x" || msg.ReplyTo.Sender != replySender || msg.ReplyTo.Text != "hi friend" {
		t.Fatalf("wrong reply or timestamp: %+v", msg)
	}
	if msg.PinnedChat == nil || *msg.PinnedChat != (tmi.PinnedChat{Amount: 500, Currency: "USD", Exponent: 2, Level: "ONE", IsSystemMessage: true}) {
		t.Errorf("wrong pinned chat metadata: %+v", msg.PinnedChat)
	}
}

func TestTypedRoomState(t *testing.T) {
	msg := typed(t, "@room-id=865895441;followers-only=-1;slow=0;emote-only=0;r9k=1 :server ROOMSTATE #potatbotat").(*tmi.RoomState)
	if msg.ChannelID != "865895441" || msg.FollowersOnly == nil || *msg.FollowersOnly != -1 || msg.Slow == nil || *msg.Slow != 0 ||
		msg.EmoteOnly == nil || *msg.EmoteOnly || msg.UniqueChat == nil || !*msg.UniqueChat || msg.SubsOnly != nil {
		t.Fatalf("partial room state update: %+v", msg)
	}
}

func TestTypedPrivmsgWithoutColon(t *testing.T) {
	msg := typed(t, ":ryanpotat!ryanpotat@ryanpotat.tmi.twitch.tv PRIVMSG #potatbotat hello").(*tmi.Privmsg)
	if string(msg.Text) != "hello" {
		t.Fatalf("text = %q", msg.Text)
	}
}

func TestTypedModeration(t *testing.T) {
	for _, tc := range []struct {
		line     string
		action   tmi.ClearChatAction
		duration time.Duration
	}{
		{":server CLEARCHAT #potatbotat", tmi.ClearAll, 0},
		{"@target-user-id=457260003 :server CLEARCHAT #potatbotat :ryanpotat", tmi.BanUser, 0},
		{"@target-user-id=457260003;ban-duration=60 :server CLEARCHAT #potatbotat :ryanpotat", tmi.TimeoutUser, time.Minute},
	} {
		msg := typed(t, tc.line).(*tmi.ClearChat)
		if msg.Action != tc.action || msg.Duration != tc.duration {
			t.Errorf("%q: got action %v, duration %v", tc.line, msg.Action, msg.Duration)
		}
	}
	msg := typed(t, "@login=ryanpotat;target-msg-id=123 :server CLEARMSG #potatbotat :\x01ACTION waves\x01").(*tmi.ClearMsg)
	if msg.SenderLogin != "ryanpotat" || msg.TargetMessageID != "123" || !msg.IsAction || string(msg.Text) != "waves" {
		t.Errorf("wrong deleted message: %+v", msg)
	}
}

func TestTypedOtherCommands(t *testing.T) {
	lines := map[string]func(tmi.Message) bool{
		":ryanpotat!ryanpotat@ryanpotat.tmi.twitch.tv JOIN #potatbotat": func(m tmi.Message) bool { return m.(*tmi.Join).Login == "ryanpotat" },
		":ryanpotat!ryanpotat@ryanpotat.tmi.twitch.tv PART #potatbotat": func(m tmi.Message) bool { return m.(*tmi.Part).Login == "ryanpotat" },
		"PING :nonce":              func(m tmi.Message) bool { return m.(*tmi.Ping).Nonce == "nonce" },
		":server PONG server :abc": func(m tmi.Message) bool { return m.(*tmi.Pong).Nonce == "abc" },
		"RECONNECT":                func(m tmi.Message) bool { return m.(*tmi.Reconnect).Command == "RECONNECT" },
		"@msg-id=msg_banned :server NOTICE * :Banned": func(m tmi.Message) bool { return m.(*tmi.Notice).MsgID == "msg_banned" },
		"@emote-sets=0,42 :server USERSTATE #potatbotat": func(m tmi.Message) bool {
			s := m.(*tmi.UserState)
			return len(s.EmoteSets) == 2 && s.EmoteSets[1] == "42"
		},
		"@user-id=509844459;display-name=9xpi :server GLOBALUSERSTATE": func(m tmi.Message) bool { return m.(*tmi.GlobalUserState).User.ID == "509844459" },
		"@message-id=5;user-id=457260003 :ryanpotat!ryanpotat@ryanpotat.tmi.twitch.tv WHISPER 9xpi :hi": func(m tmi.Message) bool {
			w := m.(*tmi.Whisper)
			return w.Recipient == "9xpi" && w.Sender.Login == "ryanpotat" && w.Sender.ID == "457260003" && w.ID == "5" && string(w.Text) == "hi"
		},
		"@new-tag=abc :server SOMETHING param :hello": func(m tmi.Message) bool {
			raw := m.(tmi.IRCMessage)
			v, ok := raw.Tag("new-tag")
			return ok && string(v) == "abc" && string(raw.Text) == "hello"
		},
	}
	for line, check := range lines {
		t.Run(line, func(t *testing.T) {
			if message := typed(t, line); !check(message) {
				t.Errorf("unexpected %#v", message)
			}
		})
	}
}

func TestTypedInvalidMessage(t *testing.T) {
	for _, line := range []string{
		"PRIVMSG #potatbotat",
		":9xpi!9xpi@9xpi.tmi.twitch.tv PRIVMSG #potatbotat",
		":server ROOMSTATE",
		"JOIN #potatbotat",
		"CLEARMSG #potatbotat",
		"WHISPER #potatbotat :hi",
		"@ban-duration=-3 CLEARCHAT #potatbotat :ryanpotat",
	} {
		if _, err := tmi.ParseMessage([]byte(line)); !errors.Is(err, tmi.ErrInvalidMessage) {
			t.Errorf("ParseMessage(%q) error = %v", line, err)
		}
	}
}

func ExampleIRCMessage_Decode() {
	line := []byte("@user-id=865895441 :potatbotat!potatbotat@potatbotat.tmi.twitch.tv PRIVMSG #potatbotat :hello")
	raw, err := tmi.ParseIRCMessage(line)
	if err != nil {
		return
	}
	message, err := raw.Clone().Decode()
	if err != nil {
		return
	}
	// The input buffer can now be reused.
	clear(line)
	if chat, ok := message.(*tmi.Privmsg); ok {
		fmt.Printf("%s (%s) in %s: %s\n", chat.Sender.Login, chat.Sender.ID, chat.Channel, chat.Text)
	}
	// Output: potatbotat (865895441) in #potatbotat: hello
}
