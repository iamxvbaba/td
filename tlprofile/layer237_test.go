package tlprofile

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/iamxvbaba/td/tg"
)

// Layer 237 retags feed.getFeed, feed.feedMessages and feed.feedMessagesNotModified,
// keeps authorization's wire ID while adding an optional sim_bind_primary flag,
// and makes the feed settings mandatory on the FeedMessages variants. Every
// historical profile keeps its own wire and drops the new members; decoding the
// historical FeedMessages variants supplies the empty settings.

func TestLayer237CanonicalProfile(t *testing.T) {
	if tg.Layer != 237 || ProfileCanonical != Profile237 {
		t.Fatalf("canonical Layer = tg:%d profile:%d, want 237", tg.Layer, ProfileCanonical)
	}
}

func layer237Authorization(simBindPrimary bool) *tg.Authorization {
	value := &tg.Authorization{
		Hash:          1,
		DeviceModel:   "device",
		Platform:      "platform",
		SystemVersion: "system",
		APIID:         1,
		AppName:       "app",
		AppVersion:    "1.0",
		DateCreated:   1,
		DateActive:    2,
		IP:            "127.0.0.1",
		Country:       "US",
		Region:        "CA",
	}
	if simBindPrimary {
		value.SetSimBindPrimary(true)
	}
	return value
}

func TestLayer237AuthorizationSimBindPrimary(t *testing.T) {
	for profile := Profile225; profile <= Profile236; profile++ {
		plain := layer232Encode(t, profile, layer237Authorization(false))
		if id := binary32(plain); id != 0xad01d61d {
			t.Fatalf("profile %d authorization id = %#08x, want 0xad01d61d", profile, id)
		}
		if rich := layer232Encode(t, profile, layer237Authorization(true)); !bytes.Equal(plain, rich) {
			t.Fatalf("sim_bind_primary leaked into profile %d", profile)
		}
	}

	rich := layer237Authorization(true)
	if id := binary32(layer232Encode(t, ProfileCanonical, rich)); id != 0xad01d61d {
		t.Fatalf("canonical authorization id = %#08x, want 0xad01d61d", id)
	}
	got := layer232RoundTrip(t, ProfileCanonical, rich).(*tg.Authorization)
	if !got.SimBindPrimary {
		t.Fatal("canonical authorization dropped sim_bind_primary")
	}
}

func layer237FeedGetFeed(withSettings bool) *tg.FeedGetFeedRequest {
	value := &tg.FeedGetFeedRequest{FilterID: 1, AddOffset: 0, Limit: 10, Hash: 2}
	if withSettings {
		settings := tg.FeedSourcesSettings{}
		settings.SetFilterIDs([]int{1, 2})
		value.SetSettings(settings)
	}
	return value
}

func TestLayer237FeedGetFeedSettings(t *testing.T) {
	// feed.getFeed and its feed.FeedMessages result only exist from Layer 235.
	for profile := Profile225; profile <= Profile234; profile++ {
		assert230EncodeRejected(t, profile, layer237FeedGetFeed(false))
	}
	for profile := Profile235; profile <= Profile236; profile++ {
		plain := layer232Encode(t, profile, layer237FeedGetFeed(false))
		if id := binary32(plain); id != 0x7e76d7d3 {
			t.Fatalf("profile %d feed.getFeed id = %#08x, want 0x7e76d7d3", profile, id)
		}
		if rich := layer232Encode(t, profile, layer237FeedGetFeed(true)); !bytes.Equal(plain, rich) {
			t.Fatalf("settings leaked into profile %d feed.getFeed", profile)
		}
	}

	rich := layer237FeedGetFeed(true)
	if id := binary32(layer232Encode(t, ProfileCanonical, rich)); id != 0x9be28f71 {
		t.Fatalf("canonical feed.getFeed id = %#08x, want 0x9be28f71", id)
	}
	if got := layer232RoundTrip(t, ProfileCanonical, rich); !reflect.DeepEqual(got, rich) {
		t.Fatalf("canonical feed.getFeed round trip = %#v", got)
	}
}

func layer237FeedSettings(expanded bool) tg.FeedSettings {
	settings := tg.FeedSettings{}
	if expanded {
		settings.SetExpandedView(true)
	}
	return settings
}

func layer237FeedMessages(expanded bool) *tg.FeedFeedMessages {
	return &tg.FeedFeedMessages{Settings: layer237FeedSettings(expanded)}
}

func layer237FeedMessagesNotModified(expanded bool) *tg.FeedFeedMessagesNotModified {
	return &tg.FeedFeedMessagesNotModified{Settings: layer237FeedSettings(expanded)}
}

func TestLayer237FeedMessagesSettings(t *testing.T) {
	// The FeedMessages variants only exist from Layer 235.
	for profile := Profile225; profile <= Profile234; profile++ {
		assert230EncodeRejected(t, profile, layer237FeedMessages(false))
		assert230EncodeRejected(t, profile, layer237FeedMessagesNotModified(false))
	}
	for profile := Profile235; profile <= Profile236; profile++ {
		plain := layer232Encode(t, profile, layer237FeedMessages(false))
		if id := binary32(plain); id != 0xdcf754b9 {
			t.Fatalf("profile %d feed.feedMessages id = %#08x, want 0xdcf754b9", profile, id)
		}
		if rich := layer232Encode(t, profile, layer237FeedMessages(true)); !bytes.Equal(plain, rich) {
			t.Fatalf("settings leaked into profile %d feed.feedMessages", profile)
		}
		if id := binary32(layer232Encode(t, profile, layer237FeedMessagesNotModified(false))); id != 0xdb1a3503 {
			t.Fatalf("profile %d feed.feedMessagesNotModified id = %#08x, want 0xdb1a3503", profile, id)
		}

		// Decoding the historical variants supplies the empty settings.
		if got := layer232RoundTrip(t, profile, layer237FeedMessages(false)); !reflect.DeepEqual(got, layer237FeedMessages(false)) {
			t.Fatalf("profile %d feed.feedMessages round trip = %#v", profile, got)
		}
		if got := layer232RoundTrip(t, profile, layer237FeedMessagesNotModified(false)); !reflect.DeepEqual(got, layer237FeedMessagesNotModified(false)) {
			t.Fatalf("profile %d feed.feedMessagesNotModified round trip = %#v", profile, got)
		}
	}

	if id := binary32(layer232Encode(t, ProfileCanonical, layer237FeedMessages(true))); id != 0xb5704d14 {
		t.Fatalf("canonical feed.feedMessages id = %#08x, want 0xb5704d14", id)
	}
	if got := layer232RoundTrip(t, ProfileCanonical, layer237FeedMessages(true)); !reflect.DeepEqual(got, layer237FeedMessages(true)) {
		t.Fatalf("canonical feed.feedMessages round trip = %#v", got)
	}
	if id := binary32(layer232Encode(t, ProfileCanonical, layer237FeedMessagesNotModified(true))); id != 0xc7a196e2 {
		t.Fatalf("canonical feed.feedMessagesNotModified id = %#08x, want 0xc7a196e2", id)
	}
	if got := layer232RoundTrip(t, ProfileCanonical, layer237FeedMessagesNotModified(true)); !reflect.DeepEqual(got, layer237FeedMessagesNotModified(true)) {
		t.Fatalf("canonical feed.feedMessagesNotModified round trip = %#v", got)
	}
}

func TestLayer237NewUpdatesDropHistorically(t *testing.T) {
	updates := []tg.UpdateClass{
		&tg.UpdateSimBindState{State: tg.AccountSimBindState{}},
		&tg.UpdateForYouSettings{Settings: tg.FeedSettings{}},
	}
	for _, update := range updates {
		for profile := Profile225; profile <= Profile236; profile++ {
			assert230EncodeRejected(t, profile, update)
		}
		if got := layer232RoundTrip(t, ProfileCanonical, update); !reflect.DeepEqual(got, update) {
			t.Fatalf("canonical %T round trip = %#v", update, got)
		}
	}
}
