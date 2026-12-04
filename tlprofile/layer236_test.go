package tlprofile

import (
	"bytes"
	"testing"

	"github.com/iamxvbaba/td/tg"
)

func TestLayer236CanonicalProfile(t *testing.T) {
	if tg.Layer != 236 || ProfileCanonical != Profile236 {
		t.Fatalf("canonical Layer = tg:%d profile:%d, want 236", tg.Layer, ProfileCanonical)
	}
}

func layer236SponsoredMessages(withNew bool) *tg.MessagesSponsoredMessages {
	value := &tg.MessagesSponsoredMessages{}
	if withNew {
		value.SetFirstAfterPosts(3)
	}
	return value
}

func TestLayer236SponsoredMessagesRetag(t *testing.T) {
	rich := layer236SponsoredMessages(true)
	plain := layer236SponsoredMessages(false)
	for profile := Profile225; profile <= Profile235; profile++ {
		historical := layer232Encode(t, profile, rich)
		if id := binary32(historical); id != 0xffda656d {
			t.Fatalf("profile %d sponsoredMessages id = %#08x, want 0xffda656d", profile, id)
		}
		if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
			t.Fatalf("first_after_posts leaked into profile %d", profile)
		}
	}

	if id := binary32(layer232Encode(t, ProfileCanonical, rich)); id != 0x9aa4ce9f {
		t.Fatalf("canonical sponsoredMessages id = %#08x, want 0x9aa4ce9f", id)
	}
	// The required sponsored-message vectors make a whole-value DeepEqual
	// comparison unreliable for zero-value fixtures; assert the retagged
	// optional member instead.
	decoded := layer232RoundTrip(t, ProfileCanonical, rich).(*tg.MessagesSponsoredMessages)
	if value, ok := decoded.GetFirstAfterPosts(); !ok || value != 3 {
		t.Fatalf("canonical sponsoredMessages first_after_posts = %d, %v", value, ok)
	}
}
