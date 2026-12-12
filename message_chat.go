package tmi

func parsePrivmsg(m IRCMessage, body []byte) *Privmsg {
	tags := indexTags(m.tags)
	text, action := messageText(body)
	msg := &Privmsg{
		IRCMessage:     m,
		ID:             tags.string("id"),
		ChannelID:      tags.string("room-id"),
		MsgID:          tags.string("msg-id"),
		Sender:         tags.user(m.Prefix.Nick),
		Text:           text,
		IsAction:       action,
		Badges:         tags.badges(),
		Color:          tags.string("color"),
		Emotes:         tags.string("emotes"),
		Bits:           tags.uint("bits"),
		CustomRewardID: tags.string("custom-reward-id"),
		Timestamp:      tags.timestamp(),
	}
	if id := tags.string("reply-parent-msg-id"); id != "" {
		msg.ReplyTo = &Reply{
			MessageID: id,
			Sender: User{
				ID:          tags.string("reply-parent-user-id"),
				Login:       tags.string("reply-parent-user-login"),
				DisplayName: tags.string("reply-parent-display-name"),
			},
			Text:              tags.string("reply-parent-msg-body"),
			ThreadParentID:    tags.string("reply-thread-parent-msg-id"),
			ThreadParentLogin: tags.string("reply-thread-parent-user-login"),
		}
	}
	if _, ok := tags.get("pinned-chat-paid-amount"); ok {
		exponent := tags.int("pinned-chat-paid-exponent")
		if exponent != nil {
			msg.PinnedChat = &PinnedChat{
				Amount:          tags.uint("pinned-chat-paid-amount"),
				Currency:        tags.string("pinned-chat-paid-currency"),
				Exponent:        *exponent,
				Level:           tags.string("pinned-chat-paid-level"),
				IsSystemMessage: tags.string("pinned-chat-paid-is-system-message") == "1",
			}
		}
	}
	return msg
}
