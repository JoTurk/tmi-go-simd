package tmi

func parsePrivmsg(m IRCMessage, body []byte) *Privmsg {
	text, action := messageText(body)
	msg := &Privmsg{
		IRCMessage:     m,
		ID:             tagString(m, "id"),
		ChannelID:      tagString(m, "room-id"),
		MsgID:          tagString(m, "msg-id"),
		Sender:         messageUser(m),
		Text:           text,
		IsAction:       action,
		Badges:         messageBadges(m),
		Color:          tagString(m, "color"),
		Emotes:         tagString(m, "emotes"),
		Bits:           tagUint(m, "bits"),
		CustomRewardID: tagString(m, "custom-reward-id"),
		Timestamp:      messageTime(m),
	}
	if id := tagString(m, "reply-parent-msg-id"); id != "" {
		msg.ReplyTo = &Reply{
			MessageID: id,
			Sender: User{
				ID:          tagString(m, "reply-parent-user-id"),
				Login:       tagString(m, "reply-parent-user-login"),
				DisplayName: tagString(m, "reply-parent-display-name"),
			},
			Text:              tagString(m, "reply-parent-msg-body"),
			ThreadParentID:    tagString(m, "reply-thread-parent-msg-id"),
			ThreadParentLogin: tagString(m, "reply-thread-parent-user-login"),
		}
	}
	if _, ok := m.Tag("pinned-chat-paid-amount"); ok {
		exponent := tagInt(m, "pinned-chat-paid-exponent")
		if exponent != nil {
			msg.PinnedChat = &PinnedChat{
				Amount:          tagUint(m, "pinned-chat-paid-amount"),
				Currency:        tagString(m, "pinned-chat-paid-currency"),
				Exponent:        *exponent,
				Level:           tagString(m, "pinned-chat-paid-level"),
				IsSystemMessage: tagString(m, "pinned-chat-paid-is-system-message") == "1",
			}
		}
	}
	return msg
}
