# Layer 236 schema review

Source: official Telegram Desktop
`dev@69d6e8cecd1ce6f8c8064e7805009fdf9c8bbd03`. `manifest.json` locks Git
blob `225fb5a7082b687ab4654c2b2b6d6b2947d9fd42` and normalized SHA-256
`8a1c4c46f42ec4dc4ce837284494a98b019ae6e8cbcfcf710a39fccdb21dcf41`. The
TDesktop source path is clean and this commit is reachable from `origin/dev`.
No client patch is part of the schema import.

Layer 236 is the second half of the 235/236 window; exact profiles 225–235
remain generated and the canonical layer moves to 236. Layer 235 is reviewed
separately in [LAYER235_REVIEW.md](LAYER235_REVIEW.md).

Relative to Layer 235 the schema adds the wallet-staking and feed-sponsored
surface and retags one definition. It adds no `Update` constructor and no
required request field, so it introduces no new policy entry of its own.

## Changed definitions

| Definition | Layer 235 | Layer 236 |
|---|---|---|
| `messages.sponsoredMessages` | `#ffda656d` | `#9aa4ce9f` (adds `first_after_posts:flags.3?int`) |

## Added definitions

New wallet staking: `walletStakingInfo#77f36bf3`, `walletStakingPrepared#3ea23faf`,
`walletStakingActionDeposit#55b9ed3b`, `walletStakingActionWithdraw#f18bd73`,
`walletStakingActionWithdrawPending#34e46ca8`,
`walletTransactionPeerStaking#9f7783f7`, `wallet.getStakingInfo#a75d90fb`,
`wallet.stake#321d6b4f` and `wallet.unstake#f46f432c`.

New feed sponsored messages: `feed.getSponsoredMessages#87af16d4`.

## Compatibility decisions

No new reviewed policy entry: the layer adds no `Update` constructor and no
required request field. `messages.sponsoredMessages` is retagged to `#9aa4ce9f`
and adds an optional field; historical profiles 225–235 keep `#ffda656d` and
drop `first_after_posts`. The new wallet-staking and feed-sponsored definitions
are canonical-only.

| Scenario | Decision |
|---|---|
| `messages.sponsoredMessages.first_after_posts` for 225–235 | Drop by the generic optional-field default. Ad-placement metadata with no permission, consent, credential or PTS meaning. |
| New wallet-staking and `feed.getSponsoredMessages` definitions in 225–235 | Unavailable (generic canonical-only default). |
| Retagged `messages.sponsoredMessages` in 225–235 | The historical wire decodes to the canonical Go type through the generic body mapping; the canonical encoder emits the historical ID. No alias and no byte bridge. |

The 353-entry policy is unchanged by Layer 236. No `Update`'s `pts`/`pts_count`
field changes and the MTProto transport schema is unchanged.

## Obligation counts and locked budgets

The final measurements cover both layers and are recorded in full in
[LAYER235_REVIEW.md](LAYER235_REVIEW.md): conversion plan 1895 new-only, 628
field-projection, 133 update-projection, 73 old-only, 38 incompatible, 24
required, 8 result, 2 discard; static model 826 projected families, 3228 rewrite
variants, 1895 unavailable variants, 484 body obligations, 4 result obligations;
semantic diff 85 signature changes, 20 same-ID signature changes, 3 result-only
changes, 18 old-only definitions; sparse execution plans 2693/1306/1261; typed
codec wires 1604; unprofiled wrapper invariants 397 with 922 known RPC wire IDs.

## Verification

The canonical pair assertion moved to Layer 236 at this review and now lives
at Layer 239 (`tlprofile/layer239_test.go:TestLayer239CanonicalProfile`) after
the Layer 238/239 bump. Regenerate with `go generate .` and re-run
`go test ./gen/... ./cmd/gotdgen ./tlprofile`, `go test ./...` and
`go vet ./gen/... ./cmd/gotdgen ./tlprofile`. Keep every prior exact profile
wire ID. This protocol change allocates no PTS/QTS, durable outbox event or
session state.
