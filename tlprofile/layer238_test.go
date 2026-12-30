package tlprofile

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/iamxvbaba/td/tg"
)

// Layer 238 retags updateChannelTooLong and walletStakingInfo while adding
// optional members. Every older profile keeps its historical wire and drops
// the new fields; Layer 238 and the canonical Layer 239 carry the new shapes.

func layer238UpdateChannelTooLong(withNew bool) *tg.UpdateChannelTooLong {
	value := &tg.UpdateChannelTooLong{ChannelID: 1}
	value.SetPts(2)
	value.SetLastMsgID(3)
	value.SetLastMsgDate(4)
	if withNew {
		value.SetLastMessage(&tg.MessageEmpty{ID: 5})
	}
	return value
}

func TestLayer238UpdateChannelTooLongRetag(t *testing.T) {
	plain := layer238UpdateChannelTooLong(false)
	rich := layer238UpdateChannelTooLong(true)
	for profile := Profile225; profile <= Profile233; profile++ {
		historical := layer232Encode(t, profile, rich)
		if id := binary32(historical); id != 0x108d941f {
			t.Fatalf("profile %d updateChannelTooLong id = %#08x, want 0x108d941f", profile, id)
		}
		if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
			t.Fatalf("last_msg/last_message fields leaked into profile %d updateChannelTooLong", profile)
		}
	}
	for profile := Profile234; profile <= Profile237; profile++ {
		historical := layer232Encode(t, profile, rich)
		if id := binary32(historical); id != 0x0f4e4e5a {
			t.Fatalf("profile %d updateChannelTooLong id = %#08x, want 0x0f4e4e5a", profile, id)
		}
		if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
			t.Fatalf("last_message leaked into profile %d updateChannelTooLong", profile)
		}
	}

	if id := binary32(layer232Encode(t, Profile238, rich)); id != 0x97926e24 {
		t.Fatalf("Layer 238 updateChannelTooLong id = %#08x, want 0x97926e24", id)
	}
	if got := layer232RoundTrip(t, Profile238, rich); !reflect.DeepEqual(got, rich) {
		t.Fatalf("Layer 238 updateChannelTooLong round trip = %#v", got)
	}
	if id := binary32(layer232Encode(t, ProfileCanonical, rich)); id != 0x54dec275 {
		t.Fatalf("canonical updateChannelTooLong id = %#08x, want 0x54dec275", id)
	}
	if got := layer232RoundTrip(t, ProfileCanonical, rich); !reflect.DeepEqual(got, rich) {
		t.Fatalf("canonical updateChannelTooLong round trip = %#v", got)
	}
}

func layer238WalletStakingInfo(withNew bool) *tg.WalletStakingInfo {
	value := &tg.WalletStakingInfo{Apr: 1.5, Staked: 2, Available: 3, PendingTon: 4, RoundClosesAt: 5}
	if withNew {
		value.SetDailyProfit(6)
		value.SetMonthlyProfit(7)
		value.SetEarnedTotal(8)
	}
	return value
}

func TestLayer238WalletStakingInfoRetag(t *testing.T) {
	plain := layer238WalletStakingInfo(false)
	rich := layer238WalletStakingInfo(true)
	for profile := Profile225; profile <= Profile235; profile++ {
		assert230EncodeRejected(t, profile, plain)
	}
	for profile := Profile236; profile <= Profile237; profile++ {
		historical := layer232Encode(t, profile, rich)
		if id := binary32(historical); id != 0x77f36bf3 {
			t.Fatalf("profile %d walletStakingInfo id = %#08x, want 0x77f36bf3", profile, id)
		}
		if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
			t.Fatalf("profit fields leaked into profile %d walletStakingInfo", profile)
		}
	}

	for profile := Profile238; profile <= ProfileCanonical; profile++ {
		if id := binary32(layer232Encode(t, profile, rich)); id != 0xd90a0d4a {
			t.Fatalf("profile %d walletStakingInfo id = %#08x, want 0xd90a0d4a", profile, id)
		}
		if got := layer232RoundTrip(t, profile, rich); !reflect.DeepEqual(got, rich) {
			t.Fatalf("profile %d walletStakingInfo round trip = %#v", profile, got)
		}
	}
}
