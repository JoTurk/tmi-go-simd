package tmi

import (
	"bytes"
	"errors"
	"slices"
	"testing"
)

func TestParseIRCMessage(t *testing.T) {
	line := []byte("@display-name=RyanPotat;user-id=457260003;custom=left=right;empty=;flag :ryanpotat!ident@ryanpotat.tmi.twitch.tv PRIVMSG #potatbotat :hi: there  \r\n")
	msg, err := ParseIRCMessage(line)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(msg.Raw, bytes.TrimSuffix(line, []byte("\r\n"))) {
		t.Errorf("Raw = %q", msg.Raw)
	}
	if msg.Command != "PRIVMSG" || string(msg.Channel) != "#potatbotat" || string(msg.Params) != ":hi: there  " || string(msg.Text) != "hi: there  " {
		t.Fatalf("unexpected message fields: %+v", msg)
	}
	if string(msg.Prefix.Nick) != "ryanpotat" || string(msg.Prefix.User) != "ident" || string(msg.Prefix.Host) != "ryanpotat.tmi.twitch.tv" {
		t.Errorf("unexpected prefix: %+v", msg.Prefix)
	}

	var keys []string
	for key := range msg.Tags() {
		keys = append(keys, string(key))
	}
	if !slices.Equal(keys, []string{"display-name", "user-id", "custom", "empty", "flag"}) {
		t.Errorf("tag keys = %q", keys)
	}
	for key, want := range map[string]string{"display-name": "RyanPotat", "user-id": "457260003", "custom": "left=right", "empty": "", "flag": ""} {
		if value, ok := msg.Tag(key); !ok || string(value) != want {
			t.Errorf("Tag(%q) = %q, %v; want %q, true", key, value, ok, want)
		}
	}
	if _, ok := msg.Tag("absent"); ok {
		t.Error("found missing tag")
	}
}

func TestParseServerMessages(t *testing.T) {
	tests := []struct {
		line    string
		channel string
		params  string
		text    string
	}{
		{":tmi.twitch.tv NOTICE * :Login authentication failed", "", "* :Login authentication failed", "Login authentication failed"},
		{":tmi.twitch.tv 353 ryanpotat = #potatbotat :9xpi joixio", "#potatbotat", "ryanpotat = #potatbotat :9xpi joixio", "9xpi joixio"},
		{":tmi.twitch.tv 366 ryanpotat #potatbotat :End of /NAMES list", "#potatbotat", "ryanpotat #potatbotat :End of /NAMES list", "End of /NAMES list"},
		{":tmi.twitch.tv CLEARMSG  #potatbotat  :example", "#potatbotat", ":example", "example"},
	}
	for _, tt := range tests {
		msg, err := ParseIRCMessage([]byte(tt.line))
		if err != nil {
			t.Fatal(err)
		}
		if string(msg.Prefix.Host) != "tmi.twitch.tv" || string(msg.Channel) != tt.channel || string(msg.Params) != tt.params || string(msg.Text) != tt.text {
			t.Errorf("ParseIRCMessage(%q) = %+v", tt.line, msg)
		}
	}
}

func TestParseTrailingParameter(t *testing.T) {
	for _, line := range []string{"PING\n", ":9xpi@9xpi.tmi.twitch.tv JOIN #potatbotat", "COMMAND middle:parameter"} {
		msg, err := ParseIRCMessage([]byte(line))
		if err != nil || msg.Text != nil {
			t.Errorf("ParseIRCMessage(%q): Text = %q, err = %v", line, msg.Text, err)
		}
	}
	msg, err := ParseIRCMessage([]byte("PRIVMSG #potatbotat :"))
	if err != nil || msg.Text == nil || len(msg.Text) != 0 {
		t.Errorf("empty trailing parameter: Text = %q, err = %v", msg.Text, err)
	}
}

func TestParseUnknownCommand(t *testing.T) {
	msg, err := ParseIRCMessage([]byte("@vendor/tag=first;vendor/tag=second :9xpi@9xpi.tmi.twitch.tv NEWCOMMAND #potatbotat :text"))
	if err != nil {
		t.Fatal(err)
	}
	value, ok := msg.Tag("vendor/tag")
	if msg.Command != "NEWCOMMAND" || !ok || string(value) != "first" ||
		string(msg.Prefix.Nick) != "9xpi" || msg.Prefix.User != nil || string(msg.Prefix.Host) != "9xpi.tmi.twitch.tv" {
		t.Errorf("unexpected fields for extension message: %+v", msg)
	}
}

func TestParseIRCMessageBorrowAndClone(t *testing.T) {
	line := []byte("@user-id=275204234 :joixio!joixio@joixio.tmi.twitch.tv PRIVMSG #potatbotat :hello")
	msg, err := ParseIRCMessage(line)
	if err != nil {
		t.Fatal(err)
	}
	owned := msg.Clone()
	copy(line[len(line)-5:], "world")
	if string(msg.Text) != "world" {
		t.Fatalf("Text = %q, want borrowed input", msg.Text)
	}
	clear(line)
	id, ok := owned.Tag("user-id")
	if !ok || string(id) != "275204234" || string(owned.Prefix.Nick) != "joixio" || string(owned.Channel) != "#potatbotat" || string(owned.Text) != "hello" {
		t.Fatalf("clone lost data when input was reused: %+v", owned)
	}
}

func TestParseInvalidMessage(t *testing.T) {
	for _, line := range []string{"", "\r\n", "@tag", ":prefix", "@ CMD", ": CMD", " PING", "PR1VMSG", "12 #potatbotat", "PING\r", "PING :a\x00b", "PING :one\r\nPING :two"} {
		if _, err := ParseIRCMessage([]byte(line)); !errors.Is(err, ErrInvalidMessage) {
			t.Errorf("ParseIRCMessage(%q) error = %v", line, err)
		}
	}
}

func TestUnescapeTag(t *testing.T) {
	value := []byte(`a\sb\:c\\d\re\nf⸝🍕\q\`)
	if got := UnescapeTag(value); got != "a b;c\\d\re\nf,🍕q" {
		t.Errorf("UnescapeTag(%q) = %q", value, got)
	}
}
