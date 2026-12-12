package tmi

import (
	"context"
	"crypto/tls"
	"sync"
	"time"
)

// Config controls the Twitch IRC connection. The zero value connects anonymously to Twitch.
type Config struct {
	Username string
	// Token accepts a Twitch user access token with or without the "oauth:" prefix.
	Token string

	// Address defaults to irc.chat.twitch.tv:6697.
	Address   string
	TLSConfig *tls.Config
}

// Client is a Twitch IRC connection. One goroutine can receive messages while others send.
type Client struct {
	config Config
	done   context.Context
	cancel context.CancelFunc

	mu   sync.Mutex
	conn *ircConn
}

// OutgoingMessage is a chat message with optional Twitch reply and tracking tags.
type OutgoingMessage struct {
	Channel       string
	Text          string
	ReplyParentID string
	ClientNonce   string
}

// Prefix identifies the sender of a message. A server prefix has only a Host.
type Prefix struct {
	Nick []byte
	User []byte
	Host []byte
}

// IRCMessage is a view into one Twitch IRC line. Treat its bytes as read-only.
// Use Clone to keep a message after the input buffer is reused.
type IRCMessage struct {
	Raw     []byte
	Prefix  Prefix
	Command string
	Channel []byte
	Params  []byte
	Text    []byte

	tags []byte
}

// Message is a typed Twitch event or an IRCMessage for an unrecognized command.
// IRC returns the original message, including all its tags.
type Message interface {
	IRC() IRCMessage
}

type User struct {
	ID          string
	Login       string
	DisplayName string
}

type Badge struct {
	Name    string
	Version string
	Info    string
}

// Privmsg is a chat message. Text excludes the CTCP wrapper for a /me action.
type Privmsg struct {
	IRCMessage
	ID             string
	ChannelID      string
	MsgID          string
	Sender         User
	Text           []byte
	IsAction       bool
	Badges         []Badge
	Color          string
	Emotes         string
	Bits           uint64
	CustomRewardID string
	ReplyTo        *Reply
	PinnedChat     *PinnedChat
	Timestamp      time.Time
}

type Reply struct {
	MessageID         string
	Sender            User
	Text              string
	ThreadParentID    string
	ThreadParentLogin string
}

type PinnedChat struct {
	Amount          uint64
	Currency        string
	Exponent        int
	Level           string
	IsSystemMessage bool
}

type Join struct {
	IRCMessage
	Login string
}

type Part Join

type Ping struct {
	IRCMessage
	Nonce string
}

type Pong Ping

type Reconnect struct {
	IRCMessage
}

type Notice struct {
	IRCMessage
	MsgID string
}

type Whisper struct {
	IRCMessage
	Recipient string
	Sender    User
	Badges    []Badge
	Color     string
	Emotes    string
	ID        string
	ThreadID  string
}

type ClearMsg struct {
	IRCMessage
	ChannelID       string
	SenderLogin     string
	TargetMessageID string
	Text            []byte
	IsAction        bool
	Timestamp       time.Time
}

type ClearChatAction uint8

type ClearChat struct {
	IRCMessage
	Action      ClearChatAction
	ChannelID   string
	TargetLogin string
	TargetID    string
	Duration    time.Duration
	Timestamp   time.Time
}

// RoomState is a partial update. A nil setting means Twitch omitted it.
type RoomState struct {
	IRCMessage
	ChannelID     string
	EmoteOnly     *bool
	SubsOnly      *bool
	UniqueChat    *bool
	FollowersOnly *int
	Slow          *time.Duration
}

type UserState struct {
	IRCMessage
	User      User
	Badges    []Badge
	EmoteSets []string
	Color     string
}

type GlobalUserState UserState

// UserNotice is a Twitch USERNOTICE.
type UserNotice struct {
	IRCMessage
	EventID       string
	Event         UserNoticeEvent
	ID            string
	ChannelID     string
	Sender        *User
	SystemMessage string
	Badges        []Badge
	Color         string
	Emotes        string
	Timestamp     time.Time
}

// UserNoticeEvent holds the fields specific to one kind of USERNOTICE.
type UserNoticeEvent interface {
	userNoticeEvent()
}

// Subscription is a new subscription or a resubscription.
type Subscription struct {
	Resub            bool
	CumulativeMonths uint64
	StreakMonths     uint64
	Plan             string
	PlanName         string
}

// Raid describes the incoming channel's raid.
type Raid struct {
	ViewerCount     uint64
	ProfileImageURL string
}

// SubscriptionGift is a gift to a specific recipient.
type SubscriptionGift struct {
	Recipient        User
	CumulativeMonths uint64
	GiftMonths       uint64
	Plan             string
	PlanName         string
}

// CommunityGift is a batch of subscriptions gifted to a channel.
type CommunityGift struct {
	Count       uint64
	SenderTotal uint64
	Plan        string
}

// GiftPaidUpgrade is a recipient continuing a gifted subscription.
type GiftPaidUpgrade struct {
	GifterLogin    string
	GifterName     string
	PromotionName  string
	PromotionGifts uint64
}

// Ritual identifies an activity such as a user's first chat message.
type Ritual struct{ Name string }

// BitsBadgeTier is the Bits threshold a user reached in this channel.
type BitsBadgeTier struct{ Tier uint64 }

// Announcement is a highlighted channel message.
type Announcement struct{ Color string }
