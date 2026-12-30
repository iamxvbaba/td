# Layer 238 schema review

Source: official Telegram Desktop
`dev@84ce107900b1dd969e2a3173ffbd464b85e4c154`. `manifest.json` locks Git
blob `f73de67b00309a98d6ac901d66ad80116425683a` and normalized SHA-256
`d501ae211227960f49ff562358547a8730fd41aa99a64c8f3721c9bb3b7fb7f2`. The
TDesktop source path is clean and this commit is reachable from `origin/dev`.
No client patch is part of the schema import.

Layer 238 is imported as an exact supported profile and is then superseded by
Layer 239 in the same paired bump; the canonical layer is 239. Exact profiles
225-238 remain generated.

Relative to Layer 237 the schema retags two constructors while adding only
optional fields, adds no definitions, and adds no `Update` constructor.

## Changed definitions

| Definition | Layer 237 | Layer 238 |
|---|---|---|
| `updateChannelTooLong` | `#f4e4e5a` | `#97926e24` (adds `last_message:flags.2?Message`) |
| `walletStakingInfo` | `#77f36bf3` | `#d90a0d4a` (adds `daily_profit:flags.2?long`, `monthly_profit:flags.3?long`, `earned_total:flags.4?long`) |

## Added definitions

None.

## Compatibility decisions

The 237-to-238 step introduces no policy obligations: the new fields
(`last_message` on `updateChannelTooLong` and `daily_profit`, `monthly_profit`,
`earned_total` on `walletStakingInfo`) are optional and drop for 225-237 through
the generic optional-field projection default, and Layer 238 retains its exact
retagged wire IDs. Layer 239 later retags `updateChannelTooLong` again; the
final 437-entry policy and the measurements for the combined 238/239 bump are
recorded in [LAYER239_REVIEW.md](LAYER239_REVIEW.md).

## Verification

Layer 238 wire oracles are in
`tlprofile/layer238_test.go:TestLayer238UpdateChannelTooLongRetag` and
`tlprofile/layer238_test.go:TestLayer238WalletStakingInfoRetag`. Layer 239 owns
the canonical profile assertion in `tlprofile/layer239_test.go`. Regenerate with
`go generate .` and re-run the suites listed in
[AGENTS.md](../../AGENTS.md) "Re-lock the measured budgets".
