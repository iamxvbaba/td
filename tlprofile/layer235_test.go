package tlprofile

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"github.com/iamxvbaba/td/bin"
	"github.com/iamxvbaba/td/tg"
)

// Layer 235 changed userFull, inputMessageReadMetric and channels.joinChannel,
// and added four updates. Every retag keeps the historical wire for older
// profiles and drops the new optional members there.

func layer235UserFull(withNew bool) *tg.UserFull {
	value := &tg.UserFull{ID: 1, CommonChatsCount: 2}
	if withNew {
		value.SetBotProfileWidget(tg.BotProfileWidget{Payload: []byte{1, 2, 3}})
	}
	return value
}

func layer235InputMessageReadMetric(withNew bool) *tg.InputMessageReadMetric {
	value := &tg.InputMessageReadMetric{
		MsgID:                         1,
		ViewID:                        2,
		TimeInViewMs:                  3,
		ActiveTimeInViewMs:            4,
		HeightToViewportRatioPermille: 5,
		SeenRangeRatioPermille:        6,
	}
	if withNew {
		value.SetRecommendationID(7)
		value.SetRecommendationRank(8)
		value.SetRecommendationRole("role")
		value.SetSurface("surface")
		value.SetEventTime(9)
	}
	return value
}

func TestLayer235RetaggedConstructors(t *testing.T) {
	cases := []struct {
		name       string
		object     func(withNew bool) bin.Object
		historical func(Profile) uint32
		canonical  uint32
		// firstNew is the first exact profile that carries the new wire.
		firstNew Profile
	}{
		{"userFull", func(n bool) bin.Object { return layer235UserFull(n) }, func(p Profile) uint32 {
			if p <= Profile231 {
				return 0x06cbe645
			}
			return 0xb90c2afd
		}, 0x12c774ad, Profile235},
		{"inputMessageReadMetric", func(n bool) bin.Object { return layer235InputMessageReadMetric(n) }, func(Profile) uint32 {
			return 0x402b4495
		}, 0xea8fc40d, Profile235},
	}
	for _, tc := range cases {
		for profile := Profile225; profile <= ProfileCanonical; profile++ {
			t.Run(fmt.Sprintf("%s/%d", tc.name, profile), func(t *testing.T) {
				if profile < tc.firstNew {
					want := tc.historical(profile)
					plain := layer232Encode(t, profile, tc.object(false))
					if id := binary32(plain); id != want {
						t.Fatalf("historical %s id = %#08x, want %#08x", tc.name, id, want)
					}
					if rich := layer232Encode(t, profile, tc.object(true)); !bytes.Equal(plain, rich) {
						t.Fatalf("Layer 235 %s fields leaked into profile %d", tc.name, profile)
					}
					return
				}
				if id := binary32(layer232Encode(t, profile, tc.object(true))); id != tc.canonical {
					t.Fatalf("canonical %s id = %#08x, want %#08x", tc.name, id, tc.canonical)
				}
				if got := layer232RoundTrip(t, profile, tc.object(true)); !reflect.DeepEqual(got, tc.object(true)) {
					t.Fatalf("canonical %s round trip = %#v", tc.name, got)
				}
			})
		}
	}
}

func TestLayer235JoinChannelForNewsDropsHistorically(t *testing.T) {
	rich := &tg.ChannelsJoinChannelRequest{Channel: &tg.InputChannelEmpty{}}
	rich.SetForNews(true)
	plain := &tg.ChannelsJoinChannelRequest{Channel: &tg.InputChannelEmpty{}}

	// Layer 225 keeps its own Updates-returning historical request.
	if id := binary32(layer232Encode(t, Profile225, rich)); id != 0x24b524c5 {
		t.Fatalf("Layer 225 joinChannel id = %#08x, want 0x24b524c5", id)
	}
	if !bytes.Equal(layer232Encode(t, Profile225, rich), layer232Encode(t, Profile225, plain)) {
		t.Fatal("for_news leaked into Layer 225")
	}

	for profile := Profile226; profile <= Profile234; profile++ {
		historical := layer232Encode(t, profile, rich)
		if id := binary32(historical); id != 0x7f6a1e22 {
			t.Fatalf("profile %d joinChannel id = %#08x, want 0x7f6a1e22", profile, id)
		}
		if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
			t.Fatalf("for_news leaked into profile %d", profile)
		}
	}

	// 235 and 236 are canonical: for_news is retained.
	for _, profile := range []Profile{Profile235, ProfileCanonical} {
		if id := binary32(layer232Encode(t, profile, rich)); id != 0x416cb50c {
			t.Fatalf("profile %d joinChannel id = %#08x, want 0x416cb50c", profile, id)
		}
		if got := layer232RoundTrip(t, profile, rich); !reflect.DeepEqual(got, rich) {
			t.Fatalf("profile %d joinChannel round trip = %#v", profile, got)
		}
	}
}

func TestLayer235NewUpdatesDropHistorically(t *testing.T) {
	updates := []tg.UpdateClass{
		&tg.UpdateReadFeed{
			FilterID:    1,
			MaxPosition: tg.FeedPosition{Date: 1, Peer: &tg.PeerUser{UserID: 1}, ID: 2},
		},
		&tg.UpdateBotProfileWidgetData{BotID: 1, ChatData: "chat"},
		&tg.UpdateBotProfileWidget{BotID: 1},
		&tg.UpdateBotProfileWidgetQuery{
			QueryID:   1,
			QueryType: &tg.WidgetQueryTypeData{},
			UserID:    2,
			Data:      []byte{1},
		},
	}
	for _, update := range updates {
		for profile := Profile225; profile <= Profile234; profile++ {
			assert230EncodeRejected(t, profile, update)
		}
		for _, profile := range []Profile{Profile235, ProfileCanonical} {
			if got := layer232RoundTrip(t, profile, update); !reflect.DeepEqual(got, update) {
				t.Fatalf("profile %d %T round trip = %#v", profile, update, got)
			}
		}
	}
}
