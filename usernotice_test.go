package tmi

import (
	"errors"
	"testing"
)

func TestUserNotice(t *testing.T) {
	const line = `@msg-id=resub;id=message;login=ryanpotat;user-id=457260003;display-name=RyanPotat;room-id=865895441;` +
		`system-msg=RyanPotat\ssubscribed!;msg-param-cumulative-months=12;msg-param-streak-months=3;` +
		`msg-param-sub-plan=1000;msg-param-sub-plan-name=Tier\sOne :tmi.twitch.tv USERNOTICE #potatbotat :one year!`
	message, err := ParseMessage([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	notice := message.(*UserNotice)
	sender := User{ID: "457260003", Login: "ryanpotat", DisplayName: "RyanPotat"}
	if notice.ID != "message" || notice.Sender == nil || *notice.Sender != sender ||
		notice.ChannelID != "865895441" || notice.SystemMessage != "RyanPotat subscribed!" || string(notice.Text) != "one year!" {
		t.Fatalf("unexpected user notice: %+v", notice)
	}
	want := Subscription{Resub: true, CumulativeMonths: 12, StreakMonths: 3, Plan: "1000", PlanName: "Tier One"}
	if notice.Event != want {
		t.Errorf("event = %#v, want %#v", notice.Event, want)
	}
}

func TestUserNoticeEvent(t *testing.T) {
	tests := []struct {
		id   string
		tags string
		want UserNoticeEvent
	}{
		{"raid", "msg-param-viewerCount=25", Raid{ViewerCount: 25}},
		{
			"anonsubgift",
			"msg-param-recipient-id=275204234;msg-param-recipient-user-name=joixio;msg-param-recipient-display-name=JOixio;msg-param-gift-months=2",
			SubscriptionGift{Recipient: User{ID: "275204234", Login: "joixio", DisplayName: "JOixio"}, GiftMonths: 2},
		},
		{"submysterygift", "msg-param-mass-gift-count=5", CommunityGift{Count: 5}},
		{"giftpaidupgrade", "msg-param-sender-login=joixio;msg-param-sender-name=JOixio", GiftPaidUpgrade{GifterLogin: "joixio", GifterName: "JOixio"}},
		{"ritual", "msg-param-ritual-name=new_chatter", Ritual{Name: "new_chatter"}},
		{"bitsbadgetier", "msg-param-threshold=100", BitsBadgeTier{Tier: 100}},
		{"announcement", "", Announcement{Color: "PRIMARY"}},
		{"future-event", "msg-param-new=1", nil},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			anonymous := tt.id == "anonsubgift" || tt.id == "submysterygift"
			sender := "login=9xpi;display-name=9xpi;user-id=509844459"
			if anonymous {
				sender = "user-id=274598607"
			}
			line := "@msg-id=" + tt.id + ";room-id=865895441;" + sender + ";" + tt.tags + " :tmi.twitch.tv USERNOTICE #potatbotat"
			message, err := ParseMessage([]byte(line))
			if err != nil {
				t.Fatal(err)
			}
			notice := message.(*UserNotice)
			if notice.EventID != tt.id || notice.Event != tt.want {
				t.Errorf("got %s %#v, want %s %#v", notice.EventID, notice.Event, tt.id, tt.want)
			}
			if anonymous && notice.Sender != nil {
				t.Error("anonymous gift includes a sender")
			}
		})
	}
}

func TestUserNoticeWithoutEventID(t *testing.T) {
	if _, err := ParseMessage([]byte(":tmi.twitch.tv USERNOTICE #potatbotat")); !errors.Is(err, ErrInvalidMessage) {
		t.Fatalf("expected invalid message, got %v", err)
	}
}
