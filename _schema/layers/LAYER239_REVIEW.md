# Layer 239 schema review

Source: official Telegram Desktop
`dev@4dbe8a81846d304ed7880e3114caff559e1379ab`. `manifest.json` locks Git
blob `442c4cba14c191f4e0752d67c404e1167bba105e` and normalized SHA-256
`24ad167a2325c28be730f940c345028585f7a1728d6a94be7a07eed2dbc1cc76`. The
TDesktop source path is clean and this commit is reachable from `origin/dev`.
No client patch is part of the schema import.

Layer 239 is the canonical layer; exact profiles 225-238 remain generated and
the canonical layer moves from 237 to 239. Layer 238 is imported first in the
same branch so its exact wire profile is preserved.

Relative to Layer 238 the schema changes 28 definitions (25 retagged wire IDs
and three same-ID optional flag additions), adds 52 definitions across the
agent, native SIM-status, transcription-timestamp, video-message display,
fragment username assignment and unlisted-gift surfaces, including two new
`Update` constructors.

## Changed definitions

| Definition | Layer 238 | Layer 239 |
|---|---|---|
| `account.confirmSimBind` | `#6dbb3e3e` | `#5a552844` (adds `status:flags.1?InputSimStatus`) |
| `account.simBindState` | `#ea80490` | `#61636c5` (adds `limited`, `prompt`, `next_check`, `last_seq`) |
| `auth.authorizationSignUpRequired` | `#44747e9a` | same wire ID; adds `sim_check_required:flags.1?true` |
| `auth.signIn` | `#8d52a951` | same wire ID; adds `auto_code_entry:flags.2?true` |
| `auth.signUp` | `#aac7b717` | same wire ID; adds `auto_code_entry:flags.1?true` |
| `botInlineMediaResult` | `#17db940b` | `#92c86cf3` (adds `transcribed`, `transcription_timestamps`) |
| `bots.setBotInfo` | `#10cf3123` | `#b8dc973e` (adds `description_photo`, `description_document`) |
| `codeSettings` | `#ad253d78` | `#f1313709` (adds `sim_status`) |
| `contacts.block` | `#2e2e8734` | `#74cf44fe` (adds `until_date:flags.1?int`) |
| `documentAttributeVideo` | `#43c57c48` | `#34b22519` (adds `display_metadata`) |
| `ephemeral.editMessage` | `#cf9c725b` | `#22bae135` (adds `transcribed`, `transcription_timestamps`) |
| `ephemeral.sendMessage` | `#ba8d5f35` | `#f3d2c453` (adds `transcribed`, `transcription_timestamps`) |
| `ephemeralMessage` | `#dd27bee9` | `#fb9b5858` (adds `transcribed`, `transcription_timestamps`) |
| `fragment.collectibleInfo` | `#6ebdff91` | `#6269af9f` (adds flags, `bot_allowed`, `backdrop`, `assigned_to`, `owner_address`, `is_assigned_to_my_wallet`, required `chats`, required `users`) |
| `inputBotInlineResultDocument` | `#fff8fdc4` | `#61fe255a` (adds `transcribed`, `transcription_timestamps`) |
| `message` | `#7600b9d3` | `#f901a47e` (adds `transcribed`, `transcription_timestamps`) |
| `messages.editInlineBotMessage` | `#a423bb51` | `#33908b3e` (adds `transcribed`, `transcription_timestamps`) |
| `messages.editMessage` | `#b106e66c` | `#56a3cbbd` (adds `transcribed`, `transcription_timestamps`) |
| `messages.sendMedia` | `#330e77f` | `#57af76ca` (adds `transcribed`, `transcription_timestamps`) |
| `messages.transcribedAudio` | `#cfb9d957` | `#1f38da69` (adds `timestamps`) |
| `messages.translateRichMessage` | `#1a542004` | `#fa72139` (adds `ref`) |
| `messages.translateText` | `#a5eec345` | `#f635d2ef` (adds `ref`) |
| `payments.resaleStarGifts` | `#947a12df` | `#4f4956e5` (adds `unlisted_count`) |
| `starGiftUnique` | `#87214192` | `#c6f3afb3` (adds `value_week_ago_usd_amount`) |
| `updateChannelTooLong` | `#97926e24` | `#54dec275` (adds `read_inbox_max_id`, `read_outbox_max_id`) |
| `updateTranscribedAudio` | `#84cd5a` | `#efbae50e` (adds `timestamps`) |
| `updateTranscribedAudioFile` | `#734c2e7b` | `#c989bb31` (adds `timestamps`) |
| `wallet.card` | `#8ed043b1` | `#20876ce1` (adds `staked_balance`, `monthly_profit`) |

## Added definitions

New agent surface: `agentSettings#41ff3dd7`, `agentProviderKey#784d7e10`,
`agentProvider#47327c87`, `agentModel#d5d43c2a`,
`agentModels#32d50b38`, `agentProviders#872297f2`,
`agentProvidersNotModified#43f756ad`, `agent.getSettings#fb0f9757`,
`agent.getProviders#ce0e7413`, `agent.setActiveProvider#bcb25188`,
`agent.connect#ff2471ec`, `agent.disconnect#9abcf719`, `agent.getModels#e8d52912`,
`agent.setEffort#78f1d2c7`, `agent.setModel#217e5447`.

New native SIM-status surface: `inputSimStatus#becc02d8`,
`inputSimSlot#7af0f2ff`, `inputSimEnvironment#6b3c7f34`,
`simBindPromptBind#6c329f87`, `simBindPromptPermission#22e0aff0`,
`simBindPromptWarning#dd3bb089`, `simMatchStatusMatched#52a9fe38`,
`simMatchStatusNoNumberOnSim#2f20488`, `simMatchStatusNoPermission#bdca781`,
`simMatchStatusNumberMismatch#6441a024`, `simMatchStatusSimMissing#82b28db6`,
`simMatchStatusUnsupported#371baa0c`, `account.simBindNonce#e051a698`,
`account.requestSimBindNative#508ffc04`,
`account.confirmSimBindNative#7ae5536d`, `account.reportSimStatus#22875ffe`.

New transcription surface: `transcriptionTimestamp#c1032f2`.

New updates: `updateDeleteMessagesUpTo#a1e909fc`,
`updateAgentSettings#ba97db77`.

New video-message display surface: `videoMessageDisplayMetadata#d42e08eb`,
`videoMessageMappedTrack#c5f46c2a`, `videoMessageShapeCircle#eb155c78`,
`videoMessageShapeHeart#db716a17`, `videoMessageShapeHexagon#3f7eac83`,
`videoMessageShapeSquircle#e7d6141a`, `videoMessageTrackEvent#bf7291fb`,
`videoMessageTrackEventDataLayout#5617ad8a`,
`videoMessageTrackEventDataPipCorner#2423aeb9`,
`videoMessageTrackEventDataPipMove#d0f23e7c`,
`videoMessageTrackEventDataShape#1792bf72`,
`videoMessageTrackEventDataTrackMap#eca706e7`, `rect#2dc04837`.

New username assignment surface: `fragment.assignUsername#62c97de4`,
`fragment.assignUsernameResultAssigned#5097fa34`,
`fragment.assignUsernameResultWallet#f70de2b1`.

New unlisted-gift surface: `payments.getUnlistedStarGifts#fb9efc85`,
`payments.unlistedStarGifts#ff089caa`.

## Compatibility decisions

The 381-entry Layer 237 policy is superseded by 437 reviewed entries. Audit of
the old policy found 361 retained keys and 20 stale keys. The 76 added keys
consist of 56 genuinely new obligations plus 20 re-keyed obligations:

- 56 genuinely new obligations: 28 `fragment.collectibleInfo` required-field
  entries (`chats`/`users` for profiles 225-238) and 28 update-projection
  entries for `updateDeleteMessagesUpTo` and `updateAgentSettings`;
- 20 re-keyed obligations: 10 Layer 228 ephemeral field-projection rejects,
  2 Layer 228 ephemeral required peer adapters (`ephemeralMessage.peer_id` and
  `ephemeral.sendMessage.peer`), and 8 `updateTranscribedAudioFile`
  update-projection drops.

This gives 361 retained + 76 added = 437 entries.

| Scenario | Decision |
|---|---|
| `updateDeleteMessagesUpTo`, `updateAgentSettings` in 225-238 | Drop (generic non-wallet update-projection default); the encoder rejects the unrepresentable update. |
| `updateTranscribedAudioFile` in 225-238 | Historical 233-238 keep `#734c2e7b` and drop `timestamps`; 225-232 cannot represent the update, so the reviewed policy drops it and the encoder rejects the unrepresentable update. The eight old update-projection keys are re-keyed after the canonical `#c989bb31` retag. |
| `fragment.collectibleInfo.chats` / `.users` in 225-238 | Default to empty vectors when decoding historical `#6ebdff91` responses. The historical shape never carried chat/user rows; rejecting would break collectible lookup. Optional Layer 239 flags drop by the generic optional-field default. |
| `ephemeralMessage.peer_id` / `ephemeral.sendMessage.peer` in Layer 228 | Re-keyed to the retagged canonical constructors; retain the existing `layerRequireLegacyEphemeralMessagePeer` / `layerRequireLegacyEphemeralSendPeer` adapters. |
| `ephemeralMessage` / `ephemeral.sendMessage` Layer 228 field projections | Re-keyed `reject-if-present` decisions for the retagged canonical field sets; no new semantics. |
| Retagged Layer 239 request/response bodies in historical profiles | Historical wire decodes to the canonical Go type through generic body mapping; canonical encoding emits the historical ID and drops optional new fields by generic default. No aliases or byte bridges. |
| New Layer 239 definitions in 225-238 | Unavailable (generic canonical-only default). |
| `fragment.collectibleInfo:chats` / `:users` canonical-to-profile | Required canonical vectors have no slot in historical shapes and are omitted by the generic required-field projection. |
| New updates' `pts`/`pts_count` | No existing `Update`'s `pts`/`pts_count` field changes; the MTProto transport schema is unchanged. |

## Obligation counts and locked budgets

Re-locked in the `gen` and `gen/semantic` suites:

- conversion plan - 1246 field-projection, 2950 new-only, 56 required, 185
  update-projection, 73 old-only, 38 incompatible, 8 result, 2 discard;
- static model - 976 projected families, 4914 rewrite variants, 2950
  unavailable variants, 818 body obligations, 4 result obligations;
- semantic diff - 111 signature changes, 24 same-ID signature changes, 3
  result-only changes, 18 old-only definitions, 27 same-ID semantic variants
  (Layer 225 alone: 88 signature changes, 20 same-ID, 2 result-only);
- sparse execution plans - 3267 body / 1402 preflight / 1434 result plans over
  38688 routes (32954 canonical-direct; retag=2 rewrite=4914 policy=745
  profile_only=73); scan model 1550 bodies / 2893 wires / 432 classes; typed
  codec 1718 wires / 3127 families / 526 classes / 355 result plans;
- unprofiled wrapper invariants - 11 bodies, 342 invariants and 960 known RPC
  wire IDs;
- generated sparse sidecar - 16.44 MiB / 419144 lines; source cap raised from
  16 MiB / 400000 lines to 17 MiB / 430000 lines;
- unresolved obligation/template count - 362.

See the test files listed in [AGENTS.md](../../AGENTS.md) "Re-lock the measured
budgets".

## Verification

The canonical pair assertion moves to Layer 239
(`tlprofile/layer239_test.go:TestLayer239CanonicalProfile`). Layer 238 wire
oracles are in `tlprofile/layer238_test.go`; Layer 239 wire oracles covering
mandatory collectible vectors, updateChannelTooLong read fields, new update
drops, transcription timestamps and optional-field drops are in
`tlprofile/layer239_test.go`. Regenerate with `go generate .` and re-run
`go test ./gen/... ./cmd/gotdgen ./tlprofile`, `go test ./...` and
`go vet ./gen/... ./cmd/gotdgen ./tlprofile`. Keep every prior exact profile
wire ID. This protocol change allocates no PTS/QTS, durable outbox event or
session state.
