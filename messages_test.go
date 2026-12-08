package main

import (
	"testing"

	"google.golang.org/api/chat/v1"
)

func TestSummaryCard(t *testing.T) {
	for _, tc := range []struct {
		m    *chat.Message
		want string
	}{
		{&chat.Message{CardsV2: []*chat.CardWithId{{Card: &chat.GoogleAppsCardV1Card{Header: &chat.GoogleAppsCardV1CardHeader{Title: "PR #42\n merged"}}}}}, "(card: PR #42 merged)"},
		{&chat.Message{CardsV2: []*chat.CardWithId{{Card: &chat.GoogleAppsCardV1Card{}}}, Cards: []*chat.Card{{Header: &chat.CardHeader{Title: "Legacy"}}}}, "(card: Legacy)"},
		{&chat.Message{CardsV2: []*chat.CardWithId{{Card: &chat.GoogleAppsCardV1Card{Sections: []*chat.GoogleAppsCardV1Section{{Widgets: []*chat.GoogleAppsCardV1Widget{{TextParagraph: &chat.GoogleAppsCardV1TextParagraph{Text: "\r\n<b>Tom &amp; Jerry</b>\r\nmore"}}}}}}}}}, "(card: Tom & Jerry more)"},
		{&chat.Message{CardsV2: []*chat.CardWithId{{}}}, "(card)"},
		{&chat.Message{Text: "hi", CardsV2: []*chat.CardWithId{{}}}, "hi"},
	} {
		if got := summary(tc.m); got != tc.want {
			t.Errorf("summary = %q, want %q", got, tc.want)
		}
	}
}
