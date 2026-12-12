package tmi

import (
	"fmt"
	"strconv"
	"strings"
)

func (Subscription) userNoticeEvent()     {}
func (Raid) userNoticeEvent()             {}
func (SubscriptionGift) userNoticeEvent() {}
func (CommunityGift) userNoticeEvent()    {}
func (GiftPaidUpgrade) userNoticeEvent()  {}
func (Ritual) userNoticeEvent()           {}
func (BitsBadgeTier) userNoticeEvent()    {}
func (Announcement) userNoticeEvent()     {}

func parseUserNotice(m IRCMessage) (Message, error) {
	id := tagString(m, "msg-id")
	if id == "" {
		return nil, fmt.Errorf("%w: USERNOTICE requires a msg-id tag", ErrInvalidMessage)
	}

	notice := &UserNotice{
		IRCMessage:    m,
		EventID:       id,
		Event:         noticeEvent(m, id),
		ID:            tagString(m, "id"),
		ChannelID:     tagString(m, "room-id"),
		SystemMessage: tagString(m, "system-msg"),
		Badges:        messageBadges(m),
		Color:         tagString(m, "color"),
		Emotes:        tagString(m, "emotes"),
		Timestamp:     messageTime(m),
	}
	sender := messageUser(m)
	// Twitch's anonymous gift events id
	const anonymousGifter = "274598607"
	if sender != (User{}) && sender.ID != anonymousGifter && !strings.HasPrefix(id, "anon") {
		notice.Sender = &sender
	}
	return notice, nil
}

func noticeEvent(m IRCMessage, id string) UserNoticeEvent {
	switch id {
	case "sub", "resub":
		return Subscription{
			Resub:            id == "resub",
			CumulativeMonths: tagUint(m, "msg-param-cumulative-months"),
			StreakMonths:     tagUint(m, "msg-param-streak-months"),
			Plan:             tagString(m, "msg-param-sub-plan"),
			PlanName:         tagString(m, "msg-param-sub-plan-name"),
		}
	case "raid":
		return Raid{
			ViewerCount:     tagUint(m, "msg-param-viewerCount"),
			ProfileImageURL: tagString(m, "msg-param-profileImageURL"),
		}
	case "subgift", "anonsubgift":
		return SubscriptionGift{
			Recipient: User{
				ID:          tagString(m, "msg-param-recipient-id"),
				Login:       tagString(m, "msg-param-recipient-user-name"),
				DisplayName: tagString(m, "msg-param-recipient-display-name"),
			},
			CumulativeMonths: tagUint(m, "msg-param-months"),
			GiftMonths:       tagUint(m, "msg-param-gift-months"),
			Plan:             tagString(m, "msg-param-sub-plan"),
			PlanName:         tagString(m, "msg-param-sub-plan-name"),
		}
	case "submysterygift", "anonsubmysterygift":
		return CommunityGift{
			Count:       tagUint(m, "msg-param-mass-gift-count"),
			SenderTotal: tagUint(m, "msg-param-sender-count"),
			Plan:        tagString(m, "msg-param-sub-plan"),
		}
	case "giftpaidupgrade", "anongiftpaidupgrade":
		return GiftPaidUpgrade{
			GifterLogin:    tagString(m, "msg-param-sender-login"),
			GifterName:     tagString(m, "msg-param-sender-name"),
			PromotionName:  tagString(m, "msg-param-promo-name"),
			PromotionGifts: tagUint(m, "msg-param-promo-gift-total"),
		}
	case "ritual":
		return Ritual{Name: tagString(m, "msg-param-ritual-name")}
	case "bitsbadgetier":
		return BitsBadgeTier{Tier: tagUint(m, "msg-param-threshold")}
	case "announcement":
		color := tagString(m, "msg-param-color")
		if color == "" {
			color = "PRIMARY"
		}
		return Announcement{Color: color}
	default:
		return nil
	}
}

func tagUint(m IRCMessage, key string) uint64 {
	value, _ := m.Tag(key)
	n, err := strconv.ParseUint(string(value), 10, 64)
	if err != nil {
		return 0
	}
	return n
}
