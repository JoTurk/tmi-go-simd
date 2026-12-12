package tmi

import (
	"fmt"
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
	tags := indexTags(m.tags)
	id := tags.string("msg-id")
	if id == "" {
		return nil, fmt.Errorf("%w: USERNOTICE requires a msg-id tag", ErrInvalidMessage)
	}

	notice := &UserNotice{
		IRCMessage:    m,
		EventID:       id,
		Event:         noticeEvent(&tags, id),
		ID:            tags.string("id"),
		ChannelID:     tags.string("room-id"),
		SystemMessage: tags.string("system-msg"),
		Badges:        tags.badges(),
		Color:         tags.string("color"),
		Emotes:        tags.string("emotes"),
		Timestamp:     tags.timestamp(),
	}
	sender := tags.user(m.Prefix.Nick)
	const anonymousGifter = "274598607"
	if sender != (User{}) && sender.ID != anonymousGifter && !strings.HasPrefix(id, "anon") {
		notice.Sender = &sender
	}
	return notice, nil
}

func noticeEvent(tags *tagIndex, id string) UserNoticeEvent {
	switch id {
	case "sub", "resub":
		return Subscription{
			Resub:            id == "resub",
			CumulativeMonths: tags.uint("msg-param-cumulative-months"),
			StreakMonths:     tags.uint("msg-param-streak-months"),
			Plan:             tags.string("msg-param-sub-plan"),
			PlanName:         tags.string("msg-param-sub-plan-name"),
		}
	case "raid":
		return Raid{
			ViewerCount:     tags.uint("msg-param-viewerCount"),
			ProfileImageURL: tags.string("msg-param-profileImageURL"),
		}
	case "subgift", "anonsubgift":
		return SubscriptionGift{
			Recipient: User{
				ID:          tags.string("msg-param-recipient-id"),
				Login:       tags.string("msg-param-recipient-user-name"),
				DisplayName: tags.string("msg-param-recipient-display-name"),
			},
			CumulativeMonths: tags.uint("msg-param-months"),
			GiftMonths:       tags.uint("msg-param-gift-months"),
			Plan:             tags.string("msg-param-sub-plan"),
			PlanName:         tags.string("msg-param-sub-plan-name"),
		}
	case "submysterygift", "anonsubmysterygift":
		return CommunityGift{
			Count:       tags.uint("msg-param-mass-gift-count"),
			SenderTotal: tags.uint("msg-param-sender-count"),
			Plan:        tags.string("msg-param-sub-plan"),
		}
	case "giftpaidupgrade", "anongiftpaidupgrade":
		return GiftPaidUpgrade{
			GifterLogin:    tags.string("msg-param-sender-login"),
			GifterName:     tags.string("msg-param-sender-name"),
			PromotionName:  tags.string("msg-param-promo-name"),
			PromotionGifts: tags.uint("msg-param-promo-gift-total"),
		}
	case "ritual":
		return Ritual{Name: tags.string("msg-param-ritual-name")}
	case "bitsbadgetier":
		return BitsBadgeTier{Tier: tags.uint("msg-param-threshold")}
	case "announcement":
		color := tags.string("msg-param-color")
		if color == "" {
			color = "PRIMARY"
		}
		return Announcement{Color: color}
	default:
		return nil
	}
}
