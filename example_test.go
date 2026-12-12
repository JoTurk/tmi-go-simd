package tmi_test

import (
	"fmt"

	"github.com/joturk/tmi-go-simd"
)

func ExampleParseMessage() {
	line := []byte("@user-id=865895441;room-id=865895441 :potatbotat!potatbotat@potatbotat.tmi.twitch.tv PRIVMSG #potatbotat :hello")
	msg, err := tmi.ParseMessage(line)
	if err != nil {
		fmt.Println(err)
		return
	}
	if chat, ok := msg.(*tmi.Privmsg); ok {
		fmt.Printf("%s (%s) in %s: %s\n", chat.Sender.Login, chat.Sender.ID, chat.Channel, chat.Text)
	}
	// Output: potatbotat (865895441) in #potatbotat: hello
}

func ExampleParseIRCMessage() {
	line := []byte("@display-name=PotatBotat;user-id=865895441;room-id=865895441 " +
		":potatbotat!potatbotat@potatbotat.tmi.twitch.tv PRIVMSG #potatbotat :hello")
	raw, err := tmi.ParseIRCMessage(line)
	if err != nil {
		fmt.Println(err)
		return
	}
	name, _ := raw.Tag("display-name")
	fmt.Printf("%s %s: %s says %s\n", raw.Command, raw.Channel, tmi.UnescapeTag(name), raw.Text)
	// Output: PRIVMSG #potatbotat: PotatBotat says hello
}
