# Layer 234 schema review

Source: official Telegram Desktop
`dev@cfcbbde709c87f4043b2cd12c4a758b592bb801e` (the repository's default
branch). The `ready` branch used as the provenance ref for Layers 229–233 no
longer exists upstream, so this import pins `dev`. `manifest.json` locks Git
blob `b9c404bb5d20379226a79b10d2c6900a2d074e9a` and normalized SHA-256
`4f9282f98a5c4044abcbec290143e62ba744a0dcb48b2f5d2f37f7af15b7d454`. The
TDesktop source path is clean and this schema commit is reachable from
`origin/dev`. No client patch is part of the schema import.

Relative to Layer 233 the schema adds 29 definitions and changes 20. Canonical
moves to 234; exact profiles 225–233 remain generated.

## Changed definitions

| Definition | Layer 233 | Layer 234 |
|---|---|---|
| `config` | `#cc1a241e` | `#cc1a241e` (adds `fpnv_allowed:flags.17?true`) |
| `payments.getResaleStarGifts` | `#7a5fa236` | `#7a5fa236` (adds `ton_only:flags.6?true`, `fragment_only:flags.7?true`) |
| `walletTransaction` | `#952dc143` | `#952dc143` (adds `suspected_spam:flags.8?true`) |
| `communityFull` | `#cbb7a507` | `#706702fb` (adds `notify_settings:flags.3?PeerNotifySettings`) |
| `draftMessage` | `#60fe3294` | `#9cb1d4fa` (adds `ai_style:flags.10?InputAiComposeStyle`) |
| `draftMessageEmpty` | `#1b0c841a` | `#22c44bc8` (adds `ai_style:flags.1?InputAiComposeStyle`) |
| `messageActionGramTransfer` | `#9329ea33` | `#34f87469` (adds `onramp_provider_name:flags.2?string`) |
| `messages.dialogs` | `#15ba6c40` | `#2dfdd993` (adds `topics:flags.0?Vector<ForumTopic>`) |
| `messages.dialogsSlice` | `#71e094f3` | `#d1747044` (adds `topics:flags.0?Vector<ForumTopic>`) |
| `messages.peerDialogs` | `#3371c354` | `#a749f3e5` (adds `topics:flags.0?Vector<ForumTopic>`) |
| `messages.forumTopics` | `#367617d3` | `#a9ce6e95` (adds `top_icons:flags.1?Vector<long>`) |
| `messages.getForumTopics` | `#3ba47bff` | `#c68c219a` (adds `icon_emoji_id:flags.1?long`, `closed:flags.2?Bool`) |
| `pageBlockBlockquoteBlocks` | `#e6e47c4` | `#2613f896` (adds `collapsed:flags.0?true`) |
| `peerSettings` | `#f47741f7` | `#2441c84b` (adds `bot_inviter_id:flags.19?long`, `bot_owner_id:flags.20?long`) |
| `starGiftUnique` | `#85f0a9cd` | `#87214192` (adds `onchain_sale`, `fixed_sale`, `my_sale`, `offer_min_amount`, `fee_bps`) |
| `updateChannelTooLong` | `#108d941f` | `#f4e4e5a` (adds `last_msg_id:flags.1?int`, `last_msg_date:flags.1?int`) |
| `updates.difference` | `#f49ca0` | `#b78fca40` (adds `topics:flags.0?Vector<ForumTopic>`) |
| `updates.differenceSlice` | `#a8fb1981` | `#7c52f53` (adds `topics:flags.0?Vector<ForumTopic>`) |
| `updates.channelDifference` | `#2064674e` | `#d29de13d` (adds `topics:flags.2?Vector<ForumTopic>`) |
| `updates.channelDifferenceTooLong` | `#a4bcc6fe` | `#15b37781` (adds `topics:flags.2?Vector<ForumTopic>`) |

Three constructors keep their wire ID and only add optional flags; the other
seventeen are retagged and gain optional flags or lists. No field is removed or
retyped, and no `Update` constructor is added in this layer. Reusing an ID is
safe for the three same-ID constructors because each already carries a `flags:#`
word and every added member is optional (`?`-gated): a historical reader ignores
the unknown flag bits and keeps its own body, and the sparse codec enforces the
same by projecting the added bit away for 225–233.

## Added definitions

New forum-topic and difference results: `messages.dialogs`, `dialogsSlice`,
`peerDialogs` and the four `updates.*Difference*` results now carry the topics
list (above), with no new standalone types.

New AI-compose: `aicompose.setChatStyle#5d9939c0`,
`inputAiComposeStyle#a82101f0`.

New onchain star-gift family: `payments.buyStarGiftOnchain#5c76a369`,
`payments.cancelStarGiftOnchainSale#a24f493a`,
`payments.updateStarGiftOnchainPrice#c240e3cf`,
`payments.starGiftOnchainSalePayload#3d1356f0`,
`payments.starGiftOnchainFixedSalePayload#82f9c2b7`,
`payments.sendStarGiftOnchainOffer#b57d903e`,
`payments.acceptStarGiftOnchainOffer#fbba9ede`,
`payments.declineStarGiftOnchainOffer#5a1186a6`,
`payments.cancelStarGiftOnchainOffer#1c12babc`,
`payments.starGiftOnchainOfferTx#fe5681cf`,
`payments.starGiftOnchainOfferTxMessage#889c8615`,
`payments.starGiftOnchainOfferTxInitState#8d6e475`,
`payments.withdrawStarsRevenueToWallet#5717e709`.

New wallet onchain-gift actions: `walletOnchainGiftActionBuy#f932b52d`,
`walletOnchainGiftActionChangePrice#480a59bd`,
`walletOnchainGiftActionDelist#9a082f8e`,
`walletOnchainGiftActionOfferAccept#f4d60e48`,
`walletOnchainGiftActionOfferCancel#65c8b78d`,
`walletOnchainGiftActionOfferCreate#e50fd20e`,
`walletOnchainGiftActionOfferDecline#c5a854ec`,
`walletOnchainGiftActionOfferExpire#da858ed0`,
`walletTransactionPeerOnchainGift#4af4aff8`.

New transcription models: `transcriptionModel#c16f15`,
`messages.getTranscriptionModels#81f6321`.

New message actions and bots: `messageActionBotInvite#e509b17b`,
`messageActionStarGiftOnchainOffer#444a6568`,
`messages.inviteUsersToBot#1db7effb`.

## Compatibility decisions

The policy is unchanged: 313 entries retained, zero stale, zero new. Layer 234
adds no `Update` constructor and no required request field, so unlike Layer 233
there is no request default or update-drop decision to review.

| Scenario | Decision |
|---|---|
| New optional flags on existing constructors (`config.fpnv_allowed`, `peerSettings.bot_inviter_id`/`bot_owner_id`, `draftMessage`/`draftMessageEmpty.ai_style`, `starGiftUnique` onchain flags, `walletTransaction.suspected_spam`, `messageActionGramTransfer.onramp_provider_name`, `pageBlockBlockquoteBlocks.collapsed`, `updateChannelTooLong.last_msg_id`/`last_msg_date`, `payments.getResaleStarGifts.ton_only`/`fragment_only`, `communityFull.notify_settings`, `messages.forumTopics.top_icons`, `messages.getForumTopics.icon_emoji_id`/`closed`, and the `topics` lists on the dialogs/difference results) | Drop for 225–233 by the generic optional-field default. These are layout, transcription, AI-compose, onchain-sale or anti-spam metadata with no permission, consent, credential or PTS meaning; each canonical constructor keeps its own field set and older profiles decode their historical body through the reviewed retag. |
| Retagged canonical constructors in 225–233 | The historical wire decodes to the canonical Go type through the generic body mapping; the canonical encoder emits the historical ID. No alias and no byte bridge. |
| New onchain star-gift, wallet onchain-action, AI-compose and transcription-model definitions in 225–233 | Unavailable (generic canonical-only default). |
| `help.getConfig` unprofiled admission | `Config` gains `fpnv_allowed`, so `help.getConfig` is no longer wire-identical across 225–234 and drops out of the wire-invariant terminal set; an unprofiled admission now requires an exact profile. `tlprofile/wrapper_sparse_test.go` exercises the invariant path with `help.getNearestDC`, which still carries no arguments and is wire-identical across 225–234. |

## Obligation counts and locked budgets

Conversion plan over the ten profiles: 1443 new-only, 517 field-projection,
93 update-projection, 73 old-only, 38 incompatible, 24 required, 8 result,
2 discard, 0 atomic-flag-group, 0 field-replacement, 0 private. Static model:
779 projected families, 3047 rewrite variants, 1443 unavailable variants,
429 body obligations and 4 result obligations. Semantic layer diff versus 234:
81 signature changes, 17 same-ID signature changes, 4 result-only changes and
18 old-only definitions. Sparse execution plans 2464/1243/1173; typed codec
wires 1581; unprofiled wrapper invariants 398 with 900 known RPC wire IDs.

## Verification matrix

`tlprofile/layer233_test.go` keeps the previous exact-profile oracles; the
canonical pair assertion moves to Layer 234. Regenerate with `go generate .`
and re-run `go test ./gen/... ./tlprofile/...`, plus the full `go test ./...`
suite and `go vet ./gen/... ./cmd/gotdgen ./tlprofile`. Keep every prior exact
profile wire ID and the Layer 230/231/232/233 oracles. This protocol change
allocates no PTS/QTS, durable outbox event or session state.

## Local verification

On Windows/amd64, Go 1.27.3:

- Schema import verified against the locked Git blob and normalized SHA-256;
  `canonical_layer` moved to 234 and `layer-234.tl` was written with its
  provenance.
- Policy audit: 313 retained entries, zero stale, zero new obligations.
- `go generate .` reproduced the canonical `tg` model plus the `tlprofile`
  sidecar with `Profile234` and `ProfileCanonical = 234`; the execution-plan
  audit was regenerated. A second generation run is byte-identical.
- Re-measured locked budgets for the tenth profile: 779 projected families,
  3047 rewrite variants, 1443 unavailable variants, 429 body obligations,
  4 result obligations, 2464/1243/1173 execution plans, 1581 typed codec wires
  and 398 unprofiled wrapper invariants.
- `go test ./... -count=1` and `go vet ./gen/... ./cmd/gotdgen ./tlprofile`
  pass, including the updated layer tests.
- Field-projection drop annotations now name their source (`the layer policy`
  vs `the reviewed layer default`) so a generic-default key is not misread as an
  explicit policy entry.

As with the Layer 233 import, the Windows checkout had a CRLF `gen/_template`,
so `go/printer` skipped doc-comment reformatting and the generated comment
layout differed from an LF generation; the generated files were canonicalized
with `go fmt` (matching the Layer 233 follow-up) before the diff was reviewed.
No client UI session or deployment is part of this verification.
