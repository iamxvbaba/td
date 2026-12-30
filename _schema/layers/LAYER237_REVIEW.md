# Layer 237 schema review

Source: official Telegram Desktop
`dev@0828b3c121778001ff9402e18473d1d5f9d8d20d`. `manifest.json` locks Git
blob `ccd931442cfd1e79ec3b2130a189f33163f94dbd` and normalized SHA-256
`8d4e3e6ff6ab3c1ff76673d61b8c8d7070d99b62400c0d72a3954a742cdcdf63`. The
TDesktop source path is clean and this commit is reachable from `origin/dev`.
No client patch is part of the schema import.

Layer 237 is the canonical layer at the time of this review; exact profiles
225-236 remain generated and the canonical layer moves to 237. Layer 238 and
Layer 239 later supersede this profile as canonical; see
[LAYER239_REVIEW.md](LAYER239_REVIEW.md).

Relative to Layer 236 the schema retags three definitions, keeps one wire ID
while adding an optional flag, and adds the SIM-bind and feed-settings surface
including two `Update` constructors.

## Changed definitions

| Definition | Layer 236 | Layer 237 |
|---|---|---|
| `authorization` | `#ad01d61d` | `#ad01d61d` (adds `sim_bind_primary:flags.6?true`) |
| `feed.feedMessagesNotModified` | `#db1a3503` | `#c7a196e2` (adds required `settings:FeedSettings`) |
| `feed.feedMessages` | `#dcf754b9` | `#b5704d14` (adds required `settings:FeedSettings`) |
| `feed.getFeed` | `#7e76d7d3` | `#9be28f71` (adds optional `settings:flags.4?FeedSourcesSettings`) |

## Added definitions

New SIM-bind: `updateSimBindState#c5adbac5`, `inputSimInfo#aa73cfff`,
`inputSimBindDiagnosticSubscription#24ece61c`,
`inputSimBindDiagnosticEvent#ca57b6f6`, `account.simBindState#ea80490`,
`account.simBindChallenge#7a0a14f5`, `account.requestSimBind#8fc93f87`,
`account.confirmSimBind#6dbb3e3e`,
`account.requestSimBindOutbound#e4c9dede`,
`account.confirmSimBindOutbound#f5e5a683`, `account.getSimBindState#4e8a6aad`,
`account.reportSimState#3e968b8`,
`account.reportSimBindDiagnostics#12573e2`.

New feed settings: `updateForYouSettings#b61725ae`,
`feedSourcesSettings#13e71cbc`, `feedSettings#721251fe`,
`inputFeedPost#86083459`, `inputFeedPostText#ebbccfce`,
`feed.hiddenChannel#b1e5b0c4`, `feed.hiddenChannels#a5c48fa`,
`feed.getSettings#c840bdc7`, `feed.setSelectedTab#fc22dbd8`,
`feed.setExpandedView#d09bf9b7`, `feed.setForYouSettings#de270467`,
`feed.translatePosts#e6d7795e`, `feed.getHiddenChannels#ed7bf82b`,
`feed.setChannelHidden#1e9646f1`.

## Compatibility decisions

The 353-entry policy gains 28 entries — two new updates × twelve historical
profiles (24 update drops) and four required-field obligations — and no key
becomes stale, for 381 entries.

| Scenario | Decision |
|---|---|
| `updateSimBindState`, `updateForYouSettings` in 225–236 | Drop (generic non-wallet update-projection default); the encoder rejects the unrepresentable update. |
| `authorization.sim_bind_primary` for 225–236 | Drop by the generic optional-field default. SIM-bind status with no credential, session or consent meaning. |
| `feed.getFeed.settings` for 225–236 | Drop by the generic optional-field default; the historical request keeps `#7e76d7d3`. |
| `feed.feedMessages.settings` / `feed.feedMessagesNotModified.settings` for 235–236 | Default to the empty `FeedSettings` (no filter, collapsed view). The historical client implied the filterless feed; rejecting would leave it unable to load the feed. |
| Retagged `feed.feedMessages` / `feed.feedMessagesNotModified` / `feed.getFeed` in historical profiles | The historical wire decodes to the canonical Go type through the generic body mapping; the canonical encoder emits the historical ID. No alias and no byte bridge. |
| New SIM-bind and feed-settings definitions in 225–236 | Unavailable (generic canonical-only default). |

The four required-field obligations are profile-to-canonical only;
canonical-to-profile simply omits the field because the historical shapes have
no slot. No `Update`'s `pts`/`pts_count` field changes and the MTProto
transport schema is unchanged.

## Obligation counts and locked budgets

Re-locked in the `gen` and `gen/semantic` suites:

- conversion plan — 2220 new-only, 646 field-projection, 157 update-projection,
  73 old-only, 38 incompatible, 28 required, 8 result, 2 discard;
- static model — 855 projected families, 3260 rewrite variants, 2220
  unavailable variants, 502 body obligations, 4 result obligations;
- semantic diff — 89 signature changes, 21 same-ID signature changes, 3
  result-only changes, 18 old-only definitions, 24 same-ID semantic variants;
- sparse execution plans — 2732 body / 1332 preflight / 1284 result plans over
  33200 routes (29436 canonical-direct); scan model 1501 bodies / 2814 wires /
  416 classes; typed codec 1614 wires;
- unprofiled wrapper invariants — 395 with 937 known RPC wire IDs.

See the test files listed in [AGENTS.md](../../AGENTS.md) "Re-lock the measured
budgets".

## Verification

The canonical pair assertion moved to Layer 237 at this review and now lives
at Layer 239 (`tlprofile/layer239_test.go:TestLayer239CanonicalProfile`) after
the Layer 238/239 bump. Regenerate with `go generate .` and re-run
`go test ./gen/... ./cmd/gotdgen ./tlprofile`, `go test ./...` and
`go vet ./gen/... ./cmd/gotdgen ./tlprofile`. Keep every prior exact profile
wire ID. This protocol change allocates no PTS/QTS, durable outbox event or
session state.
