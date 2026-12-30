package tlprofile

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/iamxvbaba/td/bin"
	"github.com/iamxvbaba/td/tg"
)

// Layer 239 adds the agent, native SIM-status, transcription-timestamp and
// video-message display families, makes chats/users mandatory on
// fragment.collectibleInfo, and retags the existing transcription and optional
// field surface. Historical profiles keep their wire IDs and drop the new
// conditionals; mandatory fragment vectors default to empty during decode.

func TestLayer239CanonicalProfile(t *testing.T) {
	if tg.Layer != 239 || ProfileCanonical != Profile239 {
		t.Fatalf("canonical Layer = tg:%d profile:%d, want 239", tg.Layer, ProfileCanonical)
	}
}

func layer239CollectibleInfo(withNew bool) *tg.FragmentCollectibleInfo {
	value := &tg.FragmentCollectibleInfo{
		PurchaseDate:   1,
		Currency:       "USD",
		Amount:         2,
		CryptoCurrency: "TON",
		CryptoAmount:   3,
		URL:            "https://fragment.com",
	}
	if withNew {
		value.BotAllowed = true
		value.OwnerAddress = "EQ"
		value.Chats = []tg.ChatClass{&tg.ChatEmpty{ID: 1}}
		value.Users = []tg.UserClass{&tg.UserEmpty{ID: 2}}
	}
	return value
}

func TestLayer239CollectibleInfoMandatoryVectors(t *testing.T) {
	var legacy bin.Buffer
	legacy.PutID(0x6ebdff91)
	legacy.PutInt(1)
	legacy.PutString("USD")
	legacy.PutLong(2)
	legacy.PutString("TON")
	legacy.PutLong(3)
	legacy.PutString("https://fragment.com")
	expected := legacy.Copy()

	decoded, err := DecodeObject(Profile238, &legacy, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	info := decoded.(*tg.FragmentCollectibleInfo)
	if info.PurchaseDate != 1 || info.Currency != "USD" || info.Amount != 2 ||
		info.CryptoCurrency != "TON" || info.CryptoAmount != 3 || info.URL != "https://fragment.com" {
		t.Fatalf("decoded collectible = %+v", info)
	}
	if len(info.Chats) != 0 || len(info.Users) != 0 || legacy.Len() != 0 {
		t.Fatalf("historical collectible defaults: chats=%d users=%d remaining=%d", len(info.Chats), len(info.Users), legacy.Len())
	}
	var encoded bin.Buffer
	if err := EncodeObject(Profile238, info, &encoded); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded.Raw(), expected) {
		t.Fatalf("historical collectible wire: %x != %x", encoded.Raw(), expected)
	}

	rich := layer239CollectibleInfo(true)
	plain := layer239CollectibleInfo(false)
	if id := binary32(layer232Encode(t, Profile238, rich)); id != 0x6ebdff91 {
		t.Fatalf("Layer 238 collectible id = %#08x, want 0x6ebdff91", id)
	}
	if !bytes.Equal(layer232Encode(t, Profile238, rich), layer232Encode(t, Profile238, plain)) {
		t.Fatal("Layer 239 collectible fields leaked into Layer 238")
	}
	if id := binary32(layer232Encode(t, ProfileCanonical, rich)); id != 0x6269af9f {
		t.Fatalf("canonical collectible id = %#08x, want 0x6269af9f", id)
	}
	if got := layer232RoundTrip(t, ProfileCanonical, rich); !reflect.DeepEqual(got, rich) {
		t.Fatalf("canonical collectible round trip = %#v", got)
	}
}

func layer239UpdateChannelTooLong(withRead bool) *tg.UpdateChannelTooLong {
	value := layer238UpdateChannelTooLong(true)
	if withRead {
		value.SetReadInboxMaxID(6)
		value.SetReadOutboxMaxID(7)
	}
	return value
}

func TestLayer239UpdateChannelTooLongReadFields(t *testing.T) {
	rich := layer239UpdateChannelTooLong(true)
	for profile := Profile225; profile <= Profile233; profile++ {
		plain := layer232Encode(t, profile, layer238UpdateChannelTooLong(false))
		if id := binary32(layer232Encode(t, profile, rich)); id != 0x108d941f {
			t.Fatalf("profile %d updateChannelTooLong id = %#08x, want 0x108d941f", profile, id)
		}
		if !bytes.Equal(layer232Encode(t, profile, rich), plain) {
			t.Fatalf("Layer 238/239 fields leaked into profile %d updateChannelTooLong", profile)
		}
	}
	for profile := Profile234; profile <= Profile237; profile++ {
		plain := layer232Encode(t, profile, layer238UpdateChannelTooLong(false))
		if id := binary32(layer232Encode(t, profile, rich)); id != 0x0f4e4e5a {
			t.Fatalf("profile %d updateChannelTooLong id = %#08x, want 0x0f4e4e5a", profile, id)
		}
		if !bytes.Equal(layer232Encode(t, profile, rich), plain) {
			t.Fatalf("Layer 238/239 fields leaked into profile %d updateChannelTooLong", profile)
		}
	}
	plain238 := layer232Encode(t, Profile238, layer238UpdateChannelTooLong(true))
	if id := binary32(layer232Encode(t, Profile238, rich)); id != 0x97926e24 {
		t.Fatalf("Layer 238 updateChannelTooLong id = %#08x, want 0x97926e24", id)
	}
	if !bytes.Equal(layer232Encode(t, Profile238, rich), plain238) {
		t.Fatal("read fields leaked into Layer 238 updateChannelTooLong")
	}
	if id := binary32(layer232Encode(t, ProfileCanonical, rich)); id != 0x54dec275 {
		t.Fatalf("canonical updateChannelTooLong id = %#08x, want 0x54dec275", id)
	}
	if got := layer232RoundTrip(t, ProfileCanonical, rich); !reflect.DeepEqual(got, rich) {
		t.Fatalf("canonical updateChannelTooLong round trip = %#v", got)
	}
}

func TestLayer239NewUpdatesDropHistorically(t *testing.T) {
	updates := []tg.UpdateClass{
		&tg.UpdateDeleteMessagesUpTo{
			Peer:     &tg.PeerUser{UserID: 1},
			MaxID:    2,
			Pts:      3,
			PtsCount: 4,
		},
		&tg.UpdateAgentSettings{
			Settings: tg.AgentSettings{
				Keys: []tg.AgentProviderKey{{Provider: "provider", KeyLast4: "1234", DateConnected: 1}},
			},
		},
	}
	for _, update := range updates {
		for profile := Profile225; profile <= Profile238; profile++ {
			assert230EncodeRejected(t, profile, update)
		}
		if got := layer232RoundTrip(t, ProfileCanonical, update); !reflect.DeepEqual(got, update) {
			t.Fatalf("canonical %T round trip = %#v", update, got)
		}
	}
}

func layer239TranscribedAudioFile(withTimestamps bool) *tg.UpdateTranscribedAudioFile {
	value := &tg.UpdateTranscribedAudioFile{TranscriptionID: 1, Text: "text"}
	if withTimestamps {
		value.SetTimestamps([]tg.TranscriptionTimestamp{{Offset: 1, TimeMs: 2}})
	}
	return value
}

func TestLayer239TranscribedAudioFileTimestamps(t *testing.T) {
	plain := layer239TranscribedAudioFile(false)
	rich := layer239TranscribedAudioFile(true)
	for profile := Profile225; profile <= Profile232; profile++ {
		assert230EncodeRejected(t, profile, plain)
	}
	for profile := Profile233; profile <= Profile238; profile++ {
		historical := layer232Encode(t, profile, rich)
		if id := binary32(historical); id != 0x734c2e7b {
			t.Fatalf("profile %d updateTranscribedAudioFile id = %#08x, want 0x734c2e7b", profile, id)
		}
		if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
			t.Fatalf("timestamps leaked into profile %d updateTranscribedAudioFile", profile)
		}
		if got := layer232RoundTrip(t, profile, plain); !reflect.DeepEqual(got, plain) {
			t.Fatalf("profile %d updateTranscribedAudioFile round trip = %#v", profile, got)
		}
	}
	if id := binary32(layer232Encode(t, ProfileCanonical, rich)); id != 0xc989bb31 {
		t.Fatalf("canonical updateTranscribedAudioFile id = %#08x, want 0xc989bb31", id)
	}
	if got := layer232RoundTrip(t, ProfileCanonical, rich); !reflect.DeepEqual(got, rich) {
		t.Fatalf("canonical updateTranscribedAudioFile round trip = %#v", got)
	}
}

func TestLayer239OptionalFieldDrops(t *testing.T) {
	type testCase struct {
		name       string
		plain      func() bin.Object
		rich       func() bin.Object
		historical func(Profile) uint32
		firstNew   Profile
		canonical  uint32
	}
	cases := []testCase{
		{
			name: "auth.authorizationSignUpRequired",
			plain: func() bin.Object {
				return &tg.AuthAuthorizationSignUpRequired{}
			},
			rich: func() bin.Object {
				return &tg.AuthAuthorizationSignUpRequired{SimCheckRequired: true}
			},
			historical: func(Profile) uint32 { return 0x44747e9a },
			firstNew:   Profile239,
			canonical:  0x44747e9a,
		},
		{
			name: "auth.signIn",
			plain: func() bin.Object {
				return &tg.AuthSignInRequest{PhoneNumber: "phone", PhoneCodeHash: "hash"}
			},
			rich: func() bin.Object {
				return &tg.AuthSignInRequest{PhoneNumber: "phone", PhoneCodeHash: "hash", AutoCodeEntry: true}
			},
			historical: func(Profile) uint32 { return 0x8d52a951 },
			firstNew:   Profile239,
			canonical:  0x8d52a951,
		},
		{
			name: "auth.signUp",
			plain: func() bin.Object {
				return &tg.AuthSignUpRequest{PhoneNumber: "phone", PhoneCodeHash: "hash", FirstName: "first", LastName: "last"}
			},
			rich: func() bin.Object {
				return &tg.AuthSignUpRequest{PhoneNumber: "phone", PhoneCodeHash: "hash", FirstName: "first", LastName: "last", AutoCodeEntry: true}
			},
			historical: func(Profile) uint32 { return 0xaac7b717 },
			firstNew:   Profile239,
			canonical:  0xaac7b717,
		},
		{
			name: "contacts.block",
			plain: func() bin.Object {
				return &tg.ContactsBlockRequest{ID: &tg.InputPeerEmpty{}}
			},
			rich: func() bin.Object {
				value := &tg.ContactsBlockRequest{ID: &tg.InputPeerEmpty{}}
				value.SetUntilDate(123)
				return value
			},
			historical: func(Profile) uint32 { return 0x2e2e8734 },
			firstNew:   Profile239,
			canonical:  0x74cf44fe,
		},
		{
			name: "messages.translateText",
			plain: func() bin.Object {
				return &tg.MessagesTranslateTextRequest{ToLang: "en"}
			},
			rich: func() bin.Object {
				value := &tg.MessagesTranslateTextRequest{ToLang: "en"}
				value.SetRef("ref")
				return value
			},
			historical: func(Profile) uint32 { return 0xa5eec345 },
			firstNew:   Profile239,
			canonical:  0xf635d2ef,
		},
		{
			name: "wallet.card",
			plain: func() bin.Object {
				return &tg.WalletCard{Address: "EQ", Balance: 5}
			},
			rich: func() bin.Object {
				value := &tg.WalletCard{Address: "EQ", Balance: 5}
				value.SetStakedBalance(6)
				value.SetMonthlyProfit(7)
				return value
			},
			historical: func(Profile) uint32 { return 0x8ed043b1 },
			firstNew:   Profile239,
			canonical:  0x20876ce1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plain := tc.plain()
			rich := tc.rich()
			if tc.name == "wallet.card" {
				for profile := Profile225; profile <= Profile231; profile++ {
					assert230EncodeRejected(t, profile, plain)
				}
			}
			start := Profile225
			if tc.name == "wallet.card" {
				start = Profile232
			}
			for profile := start; profile < tc.firstNew; profile++ {
				historical := layer232Encode(t, profile, rich)
				if id := binary32(historical); id != tc.historical(profile) {
					t.Fatalf("profile %d %s id = %#08x, want %#08x", profile, tc.name, id, tc.historical(profile))
				}
				if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
					t.Fatalf("Layer 239 fields leaked into profile %d %s", profile, tc.name)
				}
			}
			for profile := tc.firstNew; profile <= ProfileCanonical; profile++ {
				if id := binary32(layer232Encode(t, profile, rich)); id != tc.canonical {
					t.Fatalf("profile %d %s id = %#08x, want %#08x", profile, tc.name, id, tc.canonical)
				}
				if got := layer232RoundTrip(t, profile, rich); !reflect.DeepEqual(got, rich) {
					t.Fatalf("profile %d %s round trip = %#v", profile, tc.name, got)
				}
			}
		})
	}
}

func layer239StarGiftAttribute() tg.StarGiftAttributeClass {
	return &tg.StarGiftAttributeModel{
		Name:     "model",
		Document: &tg.DocumentEmpty{ID: 1},
		Rarity:   &tg.StarGiftAttributeRarityUncommon{},
	}
}

func TestLayer239RetaggedOptionalFieldDrops(t *testing.T) {
	timestamps := func() []tg.TranscriptionTimestamp {
		return []tg.TranscriptionTimestamp{{Offset: 1, TimeMs: 2}}
	}
	simStatus := func() tg.InputSimStatus {
		return tg.InputSimStatus{
			Status:    &tg.SimMatchStatusMatched{},
			Trigger:   "trigger",
			Seq:       1,
			CheckDate: 2,
		}
	}
	cases := []struct {
		name       string
		plain      func() bin.Object
		rich       func() bin.Object
		historical func(Profile) uint32
		first      Profile
		firstNew   Profile
		canonical  uint32
	}{
		{
			name: "message",
			plain: func() bin.Object {
				return &tg.Message{ID: 1, PeerID: &tg.PeerUser{UserID: 2}, Date: 3, Message: "hello"}
			},
			rich: func() bin.Object {
				value := &tg.Message{ID: 1, PeerID: &tg.PeerUser{UserID: 2}, Date: 3, Message: "hello"}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(profile Profile) uint32 {
				if profile <= Profile226 {
					return 0x95ef6f2b
				}
				return 0x7600b9d3
			},
			first:     Profile225,
			firstNew:  Profile239,
			canonical: 0xf901a47e,
		},
		{
			name: "ephemeralMessage",
			plain: func() bin.Object {
				return &tg.EphemeralMessage{
					ID:         1,
					FromID:     &tg.PeerUser{UserID: 1},
					PeerID:     &tg.PeerUser{UserID: 2},
					ReceiverID: 3,
					Date:       4,
					Message:    "ephemeral",
				}
			},
			rich: func() bin.Object {
				value := &tg.EphemeralMessage{
					ID:         1,
					FromID:     &tg.PeerUser{UserID: 1},
					PeerID:     &tg.PeerUser{UserID: 2},
					ReceiverID: 3,
					Date:       4,
					Message:    "ephemeral",
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(profile Profile) uint32 {
				if profile == Profile228 {
					return 0xd9c6dc1a
				}
				return 0xdd27bee9
			},
			first:     Profile228,
			firstNew:  Profile239,
			canonical: 0xfb9b5858,
		},
		{
			name: "ephemeral.sendMessage",
			plain: func() bin.Object {
				return &tg.EphemeralSendMessageRequest{
					Peer:       &tg.InputPeerEmpty{},
					ReceiverID: &tg.InputUserEmpty{},
					Message:    "ephemeral",
					RandomID:   1,
				}
			},
			rich: func() bin.Object {
				value := &tg.EphemeralSendMessageRequest{
					Peer:       &tg.InputPeerEmpty{},
					ReceiverID: &tg.InputUserEmpty{},
					Message:    "ephemeral",
					RandomID:   1,
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(profile Profile) uint32 {
				if profile == Profile228 {
					return 0x68cbd09f
				}
				return 0xba8d5f35
			},
			first:     Profile228,
			firstNew:  Profile239,
			canonical: 0xf3d2c453,
		},
		{
			name: "messages.transcribedAudio",
			plain: func() bin.Object {
				return &tg.MessagesTranscribedAudio{TranscriptionID: 1, Text: "text"}
			},
			rich: func() bin.Object {
				value := &tg.MessagesTranscribedAudio{TranscriptionID: 1, Text: "text"}
				value.SetTimestamps(timestamps())
				return value
			},
			historical: func(Profile) uint32 { return 0xcfb9d957 },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0x1f38da69,
		},
		{
			name: "updateTranscribedAudio",
			plain: func() bin.Object {
				return &tg.UpdateTranscribedAudio{
					Peer:            &tg.PeerUser{UserID: 1},
					MsgID:           2,
					TranscriptionID: 3,
					Text:            "text",
				}
			},
			rich: func() bin.Object {
				value := &tg.UpdateTranscribedAudio{
					Peer:            &tg.PeerUser{UserID: 1},
					MsgID:           2,
					TranscriptionID: 3,
					Text:            "text",
				}
				value.SetTimestamps(timestamps())
				return value
			},
			historical: func(Profile) uint32 { return 0x0084cd5a },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0xefbae50e,
		},
		{
			name: "documentAttributeVideo",
			plain: func() bin.Object {
				return &tg.DocumentAttributeVideo{Duration: 1.5, W: 2, H: 3}
			},
			rich: func() bin.Object {
				value := &tg.DocumentAttributeVideo{Duration: 1.5, W: 2, H: 3}
				value.SetDisplayMetadata(tg.VideoMessageDisplayMetadata{
					Events: []tg.VideoMessageTrackEvent{{
						Pts:  1,
						Data: &tg.VideoMessageTrackEventDataLayout{Swapped: true},
					}},
				})
				return value
			},
			historical: func(Profile) uint32 { return 0x43c57c48 },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0x34b22519,
		},
		{
			name: "botInlineMediaResult",
			plain: func() bin.Object {
				return &tg.BotInlineMediaResult{
					ID:          "id",
					Type:        "photo",
					SendMessage: &tg.BotInlineMessageText{Message: "caption"},
				}
			},
			rich: func() bin.Object {
				value := &tg.BotInlineMediaResult{
					ID:          "id",
					Type:        "photo",
					SendMessage: &tg.BotInlineMessageText{Message: "caption"},
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(Profile) uint32 { return 0x17db940b },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0x92c86cf3,
		},
		{
			name: "messages.editMessage",
			plain: func() bin.Object {
				return &tg.MessagesEditMessageRequest{
					Peer:    &tg.InputPeerEmpty{},
					ID:      1,
					Message: "edited",
				}
			},
			rich: func() bin.Object {
				value := &tg.MessagesEditMessageRequest{
					Peer:    &tg.InputPeerEmpty{},
					ID:      1,
					Message: "edited",
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(profile Profile) uint32 {
				if profile <= Profile226 {
					return 0x51e842e1
				}
				return 0xb106e66c
			},
			first:     Profile225,
			firstNew:  Profile239,
			canonical: 0x56a3cbbd,
		},
		{
			name: "messages.editInlineBotMessage",
			plain: func() bin.Object {
				return &tg.MessagesEditInlineBotMessageRequest{
					ID:      &tg.InputBotInlineMessageID{DCID: 1, ID: 2, AccessHash: 3},
					Message: "edited",
				}
			},
			rich: func() bin.Object {
				value := &tg.MessagesEditInlineBotMessageRequest{
					ID:      &tg.InputBotInlineMessageID{DCID: 1, ID: 2, AccessHash: 3},
					Message: "edited",
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(profile Profile) uint32 {
				if profile <= Profile226 {
					return 0x83557dba
				}
				return 0xa423bb51
			},
			first:     Profile225,
			firstNew:  Profile239,
			canonical: 0x33908b3e,
		},
		{
			name: "messages.sendMedia",
			plain: func() bin.Object {
				return &tg.MessagesSendMediaRequest{
					Peer:     &tg.InputPeerEmpty{},
					Media:    &tg.InputMediaEmpty{},
					Message:  "caption",
					RandomID: 1,
				}
			},
			rich: func() bin.Object {
				value := &tg.MessagesSendMediaRequest{
					Peer:     &tg.InputPeerEmpty{},
					Media:    &tg.InputMediaEmpty{},
					Message:  "caption",
					RandomID: 1,
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(Profile) uint32 { return 0x0330e77f },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0x57af76ca,
		},
		{
			name: "messages.translateRichMessage",
			plain: func() bin.Object {
				return &tg.MessagesTranslateRichMessageRequest{ToLang: "en"}
			},
			rich: func() bin.Object {
				value := &tg.MessagesTranslateRichMessageRequest{ToLang: "en"}
				value.SetRef("ref")
				return value
			},
			historical: func(Profile) uint32 { return 0x1a542004 },
			first:      Profile228,
			firstNew:   Profile239,
			canonical:  0x0fa72139,
		},
		{
			name: "ephemeral.editMessage",
			plain: func() bin.Object {
				return &tg.EphemeralEditMessageRequest{
					ReceiverID: &tg.InputUserEmpty{},
					ID:         1,
				}
			},
			rich: func() bin.Object {
				value := &tg.EphemeralEditMessageRequest{
					ReceiverID: &tg.InputUserEmpty{},
					ID:         1,
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(Profile) uint32 { return 0xcf9c725b },
			first:      Profile229,
			firstNew:   Profile239,
			canonical:  0x22bae135,
		},
		{
			name: "bots.setBotInfo",
			plain: func() bin.Object {
				return &tg.BotsSetBotInfoRequest{LangCode: "en"}
			},
			rich: func() bin.Object {
				value := &tg.BotsSetBotInfoRequest{LangCode: "en"}
				value.SetDescriptionPhoto(&tg.InputPhotoEmpty{})
				value.SetDescriptionDocument(&tg.InputDocumentEmpty{})
				return value
			},
			historical: func(Profile) uint32 { return 0x10cf3123 },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0xb8dc973e,
		},
		{
			name: "account.confirmSimBind",
			plain: func() bin.Object {
				return &tg.AccountConfirmSimBindRequest{PhoneCodeHash: "hash", PhoneCode: "code"}
			},
			rich: func() bin.Object {
				value := &tg.AccountConfirmSimBindRequest{PhoneCodeHash: "hash", PhoneCode: "code"}
				value.SetStatus(simStatus())
				return value
			},
			historical: func(Profile) uint32 { return 0x6dbb3e3e },
			first:      Profile237,
			firstNew:   Profile239,
			canonical:  0x5a552844,
		},
		{
			name: "inputBotInlineResultDocument",
			plain: func() bin.Object {
				return &tg.InputBotInlineResultDocument{
					ID:          "id",
					Type:        "document",
					Document:    &tg.InputDocumentEmpty{},
					SendMessage: &tg.InputBotInlineMessageText{Message: "caption"},
				}
			},
			rich: func() bin.Object {
				value := &tg.InputBotInlineResultDocument{
					ID:          "id",
					Type:        "document",
					Document:    &tg.InputDocumentEmpty{},
					SendMessage: &tg.InputBotInlineMessageText{Message: "caption"},
				}
				value.SetTranscribed(true)
				value.SetTranscriptionTimestamps(timestamps())
				return value
			},
			historical: func(Profile) uint32 { return 0xfff8fdc4 },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0x61fe255a,
		},
		{
			name: "account.simBindState",
			plain: func() bin.Object {
				return &tg.AccountSimBindState{Bound: true, UntilDate: 1}
			},
			rich: func() bin.Object {
				value := &tg.AccountSimBindState{Bound: true, UntilDate: 1}
				value.SetLimited(true)
				value.SetPrompt(&tg.SimBindPromptBind{})
				value.SetNextCheck(2)
				value.SetLastSeq(3)
				return value
			},
			historical: func(Profile) uint32 { return 0x0ea80490 },
			first:      Profile237,
			firstNew:   Profile239,
			canonical:  0x061636c5,
		},
		{
			name: "codeSettings",
			plain: func() bin.Object {
				return &tg.CodeSettings{AllowFlashcall: true}
			},
			rich: func() bin.Object {
				value := &tg.CodeSettings{AllowFlashcall: true}
				value.SetSimStatus(simStatus())
				return value
			},
			historical: func(Profile) uint32 { return 0xad253d78 },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0xf1313709,
		},
		{
			name: "payments.resaleStarGifts",
			plain: func() bin.Object {
				return &tg.PaymentsResaleStarGifts{
					Count: 1,
					Gifts: []tg.StarGiftClass{
						&tg.StarGift{ID: 1, Sticker: &tg.DocumentEmpty{ID: 2}, Stars: 3, ConvertStars: 4},
					},
					Chats: []tg.ChatClass{&tg.ChatEmpty{ID: 1}},
					Users: []tg.UserClass{&tg.UserEmpty{ID: 2}},
				}
			},
			rich: func() bin.Object {
				value := &tg.PaymentsResaleStarGifts{
					Count: 1,
					Gifts: []tg.StarGiftClass{
						&tg.StarGift{ID: 1, Sticker: &tg.DocumentEmpty{ID: 2}, Stars: 3, ConvertStars: 4},
					},
					Chats: []tg.ChatClass{&tg.ChatEmpty{ID: 1}},
					Users: []tg.UserClass{&tg.UserEmpty{ID: 2}},
				}
				value.SetUnlistedCount(5)
				return value
			},
			historical: func(Profile) uint32 { return 0x947a12df },
			first:      Profile225,
			firstNew:   Profile239,
			canonical:  0x4f4956e5,
		},
		{
			name: "starGiftUnique",
			plain: func() bin.Object {
				return &tg.StarGiftUnique{
					ID:                 1,
					GiftID:             2,
					Title:              "Title",
					Slug:               "slug",
					Num:                3,
					Attributes:         []tg.StarGiftAttributeClass{layer239StarGiftAttribute()},
					AvailabilityIssued: 4,
					AvailabilityTotal:  5,
				}
			},
			rich: func() bin.Object {
				value := &tg.StarGiftUnique{
					ID:                 1,
					GiftID:             2,
					Title:              "Title",
					Slug:               "slug",
					Num:                3,
					Attributes:         []tg.StarGiftAttributeClass{layer239StarGiftAttribute()},
					AvailabilityIssued: 4,
					AvailabilityTotal:  5,
				}
				value.SetValueWeekAgoUsdAmount(6)
				return value
			},
			historical: func(profile Profile) uint32 {
				if profile <= Profile233 {
					return 0x85f0a9cd
				}
				return 0x87214192
			},
			first:     Profile225,
			firstNew:  Profile239,
			canonical: 0xc6f3afb3,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plain := tc.plain()
			rich := tc.rich()
			for profile := Profile225; profile < tc.first; profile++ {
				assert230EncodeRejected(t, profile, plain)
			}
			for profile := tc.first; profile < tc.firstNew; profile++ {
				historical := layer232Encode(t, profile, rich)
				if id := binary32(historical); id != tc.historical(profile) {
					t.Fatalf("profile %d %s id = %#08x, want %#08x", profile, tc.name, id, tc.historical(profile))
				}
				if !bytes.Equal(historical, layer232Encode(t, profile, plain)) {
					t.Fatalf("Layer 239 fields leaked into profile %d %s", profile, tc.name)
				}
			}
			for profile := tc.firstNew; profile <= ProfileCanonical; profile++ {
				if id := binary32(layer232Encode(t, profile, rich)); id != tc.canonical {
					t.Fatalf("profile %d %s id = %#08x, want %#08x", profile, tc.name, id, tc.canonical)
				}
				if got := layer232RoundTrip(t, profile, rich); !reflect.DeepEqual(got, rich) {
					t.Fatalf("profile %d %s round trip = %#v", profile, tc.name, got)
				}
			}
		})
	}
}
