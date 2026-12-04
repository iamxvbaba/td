# Layer 235 schema review

Source: official Telegram Desktop
`dev@38dc2f5bb8ddbf4ff94bbbab86147df1b642a581`. `manifest.json` locks Git
blob `067dfb1d894e8975b604da1495e24cb3ccb367f4` and normalized SHA-256
`01fecf7edd1d863bd590d77e9c549cf705c41ebfd8082916d7825abb79e40db7`. The
TDesktop source path is clean and this commit is reachable from `origin/dev`.
No client patch is part of the schema import.

Relative to Layer 234 the schema adds the feed, bot-profile-widget and voip
surface and changes six definitions. Canonical moves to 235; exact profiles
225–234 remain generated. Layer 236 is imported in the same change window, so
the final canonical layer and locked budgets are recorded in
[LAYER236_REVIEW.md](LAYER236_REVIEW.md); the per-layer decisions below are
still this layer's obligations.

## Changed definitions

| Definition | Layer 234 | Layer 235 |
|---|---|---|
| `dialog` | `#fc89f7f3` | `#fc89f7f3` (adds `spam:flags.7?true`) |
| `peerSettings` | `#2441c84b` | `#2441c84b` (adds `spam:flags.21?true`) |
| `starGift` | `#313a9547` | `#313a9547` (adds `new:flags.14?true`) |
| `userFull` | `#b90c2afd` | `#12c774ad` (adds `bot_profile_widget:flags2.28?BotProfileWidget`) |
| `inputMessageReadMetric` | `#402b4495` | `#ea8fc40d` (adds `recommendation_id:flags.0?long`, `recommendation_rank:flags.1?int`, `recommendation_role:flags.2?string`, `surface:flags.3?string`, `event_time:flags.4?int`) |
| `channels.joinChannel` | `#7f6a1e22` | `#416cb50c` (adds `for_news:flags.0?true`) |

Three constructors keep their wire ID and only add optional flags; the other
three are retagged and add optional fields. No field is removed or retyped.
Reusing an ID is safe for the three same-ID constructors because each already
carries a `flags:#` word and every added member is optional.

## Added definitions

New feed surface: `feedPosition#5059dc73`, `feed.feedMessages#dcf754b9`,
`feed.feedMessagesNotModified#db1a3503`, `feedItemMessage#7e73b3a5`,
`feedItemMessageGroup#652f4c71`, `feedItemInterestCategories#6be7187b`,
`feed.forYouFeed#bea16ebd`, `feed.interestCategory#6c4666e3`,
`feed.interestCategories#ecb62fa0`, `feed.interestCategoriesNotModified#79cf2195`,
`inputFeedEvent#6f89170e`, plus the RPCs `feed.getFeed#7e76d7d3`,
`feed.readFeed#b436c1ff`, `feed.getForYou#33b8e5eb`,
`feed.getInterestCategories#ba7a1dba`, `feed.setInterestCategories#9f2958dc`,
`feed.likePost#1b4b627e` and `feed.dislikePost#4d70175c`.

New bot-profile widgets: `botProfileWidget#7c1a8022`,
`bots.getProfileWidgetQueryAnswer#85748074`,
`bots.editProfileWidgetData#35ff9572`,
`bots.editProfileWidgetChatData#fcc22359` and
`bots.getProfileWidgetPublicData#72a0d773`.

New and changed RPCs: `channels.editChannelNews#d704f985`,
`bots.setBotSettings#7cc0c0ca`, `messages.reportFeedEvents#e4a2d5d0`,
`messages.reportNotSpam#cbc097bb`, `messages.getVoipModels#208de40b`,
`voipModel#1736aece` and `payments.getResaleStarGiftsMerged#6d2df2ad`.

New updates: `updateBotProfileWidgetQuery#a9e0f526`,
`updateBotProfileWidgetData#e8c61aa8`, `updateBotProfileWidget#8ecbfbed` and
`updateReadFeed#74585fb1`.

## Compatibility decisions

Layer 235 adds four `Update` constructors and retags `channels.joinChannel`, so
unlike Layer 234 it produces new obligations. The 313-entry Layer 234 policy
gains 42 entries (40 update drops and two re-keyed joinChannel result adapters)
and loses two stale joinChannel result keys, for 353 entries total.

| Scenario | Decision |
|---|---|
| `channels.joinChannel` canonical-to-profile 225 | Historical Layer 225 returns `Updates`, so the existing `layerAdaptChatInviteJoinResultToUpdates` adapter is re-keyed to the new canonical wire `#416cb50c` and shape. |
| `channels.joinChannel` profile-to-canonical 225 | The existing `layerAdaptUpdatesToChatInviteJoinResult` adapter is re-keyed symmetrically. |
| `channels.joinChannel.for_news` for 225–234 | Drop by the generic optional-field default. The flag is a feed-routing hint with no permission, consent, credential or PTS meaning; a historical request cannot express it and a historical client keeps its own body. |
| Four new updates (`updateBotProfileWidgetQuery`, `updateBotProfileWidgetData`, `updateBotProfileWidget`, `updateReadFeed`) for 225–234 | Drop (canonical-only, no PTS/QTS meaning that a historical client can apply). Matches every non-wallet update added since Layer 230. |
| New feed, bot-profile-widget, voip and resale-merged definitions for 225–234 | Unavailable (generic canonical-only default). |
| New optional fields on existing constructors (`dialog.spam`, `peerSettings.spam`, `starGift.new`, `userFull.bot_profile_widget`, `inputMessageReadMetric` recommendation fields) | Drop for 225–234 by the generic optional-field default. Anti-spam, layout and recommendation metadata only. |

No `Update`'s `pts`/`pts_count` field changes and the MTProto transport schema is
unchanged.

## Obligation counts and locked budgets

Final conversion plan over the now twelve profiles (225–236): 1895 new-only,
628 field-projection, 133 update-projection, 73 old-only, 38 incompatible, 24
required, 8 result, 2 discard, 0 atomic-flag-group, 0 field-replacement,
0 private. Semantic layer diff versus 236: 85 signature changes, 20 same-ID
signature changes, 3 result-only changes and 18 old-only definitions. Static
model: 826 projected families, 3228 rewrite variants, 1895 unavailable
variants, 484 body obligations and 4 result obligations. Sparse execution
plans 2693/1306/1261; typed codec wires 1604; unprofiled wrapper invariants 397
with 922 known RPC wire IDs.

## Verification

`tlprofile/layer235_test.go` / `tlprofile/layer236_test.go` and the previous
exact-profile oracles are kept; the canonical pair assertion moves to Layer 236.
Regenerate with `go generate .`
and re-run `go test ./gen/... ./cmd/gotdgen ./tlprofile`, `go test ./...` and
`go vet ./gen/... ./cmd/gotdgen ./tlprofile`. Keep every prior exact profile
wire ID. This protocol change allocates no PTS/QTS, durable outbox event or
session state.

## Hand-written follow-ons

- `channels.joinChannel` gained `for_news`, so the generated
  `tg.Client.ChannelsJoinChannel` no longer unpacks its single argument and now
  takes `*tg.ChannelsJoinChannelRequest`. `telegram/message/sender.go` and
  `telegram/peers/channel.go` were updated to pass the request struct.
- `feed.getInterestCategories` is a new cached query (result
  `feed.interestCategories` with a `NotModified` sibling and no `Hash` field),
  so cachedgen emits a `computeHash` call; a matching
  `FeedGetInterestCategories.computeHash` was added to
  `telegram/query/cached/compute_hash.go`.

## Generator formatting fix

The Layer 233 and 234 imports both needed a manual `go fmt` afterwards because
`go/format.Source` is not idempotent for the links, numbered references and
indented examples emitted by the documentation templates, and because a CRLF
`gen/_template` checkout made `go/printer` skip doc-comment reformatting
entirely. `cmd/gotdgen` now formats rendered output with
`formatSourceCanonical`, which reaches the committed `gofmt` fixpoint, so a
plain `go generate` reproduces the checked-in files byte for byte and no manual
formatting step is required. `cmd/gotdgen/format_test.go` locks the fixpoint
behaviour.
