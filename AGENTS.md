# AGENTS.md

Canonical instructions for **every** coding agent working in this repository
(Claude Code, Codex, Cursor, Zed, …). `CLAUDE.md` is only a pointer that imports
this file — edit AGENTS.md, never CLAUDE.md.

`gotd/td` is a pure-Go implementation of the Telegram
[MTProto 2.0](https://core.telegram.org/mtproto) protocol and a client built on
top of it, for users and bots. This fork (`github.com/iamxvbaba/td`) extends
upstream with a versioned multi-layer schema (`_schema/layers/`) and a generated
exact-profile sidecar (`tlprofile`).

## Read first

- **[ARCHITECTURE.md](ARCHITECTURE.md)** — the layered design (binary → transport → crypto →
  `mtproto` connection → `pool` → high-level `telegram.Client`), the request lifecycle, the code
  generation pipeline, and what every package does. Read it before making non-trivial changes; it is
  the authoritative map of the codebase and is kept current.
- **[CONTRIBUTING.md](CONTRIBUTING.md)** — coding guidelines ([Uber style](https://github.com/uber-go/guide/blob/master/style.md)),
  testing-on-test-servers rules, and the allocation-testing expectations for hot paths.
- **[_schema/layers/README.md](_schema/layers/README.md)** — the multi-layer schema universe,
  `manifest.json`/`policy.json`, the import and policy-audit workflow, and the per-layer review
  records. Read it before touching the schema.

## Reference implementations

`../../telegram` (i.e. `/src/telegram`) holds local clones of the official Telegram source — use them
to resolve protocol/API questions, error semantics, and undocumented behavior rather than guessing:

| Repo | Use for |
| --- | --- |
| `tdlib` | Canonical client behavior; the reference this project aims for parity with |
| `tdesktop` | Telegram Desktop; source of the `api.tl` schema and MTProto details |
| `android` | Official Android client (Java/C++) |
| `ios` | Official iOS client |
| `telegram-bot-api` | Bot API server; bot-specific semantics |
| `mtproxy` | MTProxy reference (faketls, obfuscation) |
| `tgcalls` | Voice/video call protocol reference |

### Filling

```bash
cd ../../
mkdir telegram
gh repo clone telegramdesktop/tdesktop
gh repo clone DrKLO/Telegram android
gh repo clone tdlib/td tdlib
gh repo clone tdlib/telegram-bot-api
gh repo clone TelegramMessenger/Telegram-iOS ios
gh repo clone TelegramMessenger/tgcalls
gh repo clone TelegramMessenger/MTProxy
```

## Commands

Go 1.25 (`go.mod`). CI runs against `oldstable` and `stable`.

```console
make test          # go test --timeout 5m -race ./...   (see go.test.sh)
make coverage      # coverage run, filters generated tl_*_gen.go (see go.coverage.sh)
make generate      # regenerate code from _schema/*.tl (go generate ./...)
make check_generated   # generate + `git diff --exit-code`; CI fails if generated code is stale
golangci-lint run  # lint; config in .golangci.yml
```

Run a single test / package:

```console
go test ./telegram/... -run TestClient_Connect
go test -race ./mtproto/...
```

## Things that bite

- **Generated code.** The `tg`, `tg/e2e`, `mt`, `tgtrace`, and `tlprofile` packages (and any
  `tl_*_gen.go` file) are generated from `_schema/*.tl` by `cmd/gotdgen` (templates in `gen/`).
  **Never edit `*_gen.go` by hand** — change the schema or the generator and run `make generate`. CI
  enforces this via `make check_generated`.
- **Generated output is canonical `gofmt`.** `cmd/gotdgen` formats rendered output to the committed
  `gofmt` fixpoint (`formatSourceCanonical` in `cmd/gotdgen/main.go`), so a plain `go generate`
  reproduces the checked-in files. **Never run `gofmt`/`go fmt` over the tree after generating** —
  it reformats hand-written files whose layout differs from the committed baseline and pollutes the
  diff. If generated output differs only by doc-comment whitespace, that is a generator bug: fix
  `formatSourceCanonical` and add/extend `cmd/gotdgen/format_test.go`, do not reformat by hand.
- **Schema updates** are deliberate: `make download_schema generate` pulls a new layer from
  tdesktop. Don't bump layers early (multiple in-flight layer versions cause breakage) — see
  CONTRIBUTING.md and the runbook below.
- **Offline testing.** Use `tgmock` (a mock `tg.Invoker`) to unit-test client helpers, and `tgtest`
  (an in-process pure-Go Telegram server, with `tgtest/cluster` for multi-DC) for end-to-end tests.
  Tests run with `-race`; never test against production Telegram servers. For time-dependent logic
  (pings, retries, timeouts) use the `clock` abstraction backed by `gotd/neo`, not `time` directly.
- **No runtime reflection.** `bin` serialization is non-streaming and reflection-free by design;
  keep hot paths allocation-light and verify with `testutil.ZeroAlloc` / `testutil.MaxAlloc` (see
  CONTRIBUTING.md "Testing allocations").
- **Context error semantics.** On context cancellation, return the wrapped `ctx.Err()`, never the
  underlying transport error.
- **`go-faster/errors.Wrap` does not short-circuit on nil.** `errors.Wrap(nil, msg)` returns a
  *non-nil* error (unlike `pkg/errors`). Guard with `if err != nil { return errors.Wrap(err, ...) }`
  before wrapping a result that may be nil.
- New external dependencies should be isolated in a subpackage so they don't leak into the core
  `clock`/`mtproto` tree (e.g. `clock/ntp` keeps `beevik/ntp` out of core).

## Commits & PRs

- [Conventional Commits](https://www.conventionalcommits.org/) (enforced by commitlint in CI), e.g.
  `feat(telegram): ...`, `fix(rpc): ...`.
- Branch off `main`; one focused PR per change.

---

# Updating the protocol schema layer

This is the runbook for a Telegram Desktop layer bump. It exists because the
workflow is not `make download_schema generate` — it is a locked provenance
import, a reviewed policy diff, a regeneration, and a locked-budget update. Do
all of it; do not skip the review or the tests.

The authoritative detail is [_schema/layers/README.md](_schema/layers/README.md).
The prerequisites:

- A local `tdesktop` checkout (the reference clones above). A blobless clone
  (`git clone --filter=blob:none --no-checkout https://github.com/telegramdesktop/tdesktop.git`)
  is enough and fast.
- Go 1.25+.
- The layer number(s) in the upstream `dev` branch (`Telegram/SourceFiles/mtproto/scheme/api.tl`
  ends with `// LAYER N`).

## 0. Sync and branch

```console
git fetch origin
git checkout main && git merge --ff-only origin/main
git checkout -b feat/canonical-layer-NNN
```

Keep one branch per bump (both layers of a window may share it). Preserve the
`github.com/iamxvbaba/td` module boundary.

## 1. Find the exact provenance commits

The canonical source is Telegram Desktop `dev`. Find the commit that introduced
each layer and fetch the exact bytes; never guess a commit or reuse a working
tree file:

```console
# list commits touching the schema (full 40-hex SHA, oldest first is not guaranteed)
gh api 'repos/telegramdesktop/tdesktop/commits?path=Telegram/SourceFiles/mtproto/scheme/api.tl&per_page=20' \
  --jq '.[] | "\(.sha) \(.commit.author.date) \(.commit.message | split("\n")[0])"'
```

Then, in the blobless checkout, materialize the exact Git blob and verify it:

```console
# layer N at commit <sha>
git -C ../tdesktop fetch origin <sha>          # if not already reachable
git -C ../tdesktop show <sha>:Telegram/SourceFiles/mtproto/scheme/api.tl > ../tdesktop/api-N.tl
git -C ../tdesktop hash-object --path=Telegram/SourceFiles/mtproto/scheme/api.tl ../tdesktop/api-N.tl
git -C ../tdesktop rev-parse <sha>:Telegram/SourceFiles/mtproto/scheme/api.tl
```

The `hash-object` result (attribute-filtered, so LF blobs are compared
correctly even on a Windows CRLF checkout) MUST equal `rev-parse`. Record for
each layer: the 40-hex commit, the Git blob, and the SHA-256 of the file.

## 2. Import into the manifest

Import the oldest missing layer first. Use `--schema-import-canonical=false` for
every layer except the newest, so only the final import rebuilds
`_schema/telegram.tl`:

```console
go run ./cmd/gotdgen --schema-manifest _schema/layers/manifest.json `
  --schema-import ../tdesktop/api-235.tl `
  --schema-import-git-dir ../tdesktop `
  --schema-import-commit <40-hex-sha-235> `
  --schema-import-canonical=false

go run ./cmd/gotdgen --schema-manifest _schema/layers/manifest.json `
  --schema-import ../tdesktop/api-236.tl `
  --schema-import-git-dir ../tdesktop `
  --schema-import-commit <40-hex-sha-236>
```

If a Layer already exists with different provenance, add
`--schema-import-replace` deliberately and explain why in the review doc. If
the imported layer is below the canonical layer, the import refuses a backwards
move.

## 3. Audit and review the policy

```console
go run ./cmd/gotdgen --schema-manifest _schema/layers/manifest.json `
  --layer-policy _schema/layers/policy.json `
  --layer-policy-audit _schema/layers/policy.audit.json `
  --layer-policy-merge _schema/layers/policy.next.json
```

It prints `retained=… stale=… new=…`. Review every `new` and `stale` entry:

- **`stale`** are keys that no longer match a generated obligation (for example
  a constructor that was retagged). They are dropped.
- **`new`** are obligations with no decision. Mechanical defaults (a new
  canonical-only optional field, a new canonical-only definition) do NOT appear
  here — they carry a generated default. New entries are usually: a new
  `Update` constructor (action `drop` for historical profiles, unless it carries
  wallet/TON session meaning, which `reject`s), a changed RPC result (re-key the
  existing `adapter` hook), a changed required request field (`default`,
  `adapter`, or `reject`), and so on.

The reviewed decision logic is `realLayerResolution` in
`gen/layer_real_policy_test.go`, and the test regenerates `policy.json` from it:

```console
$env:UPDATE_LAYER_POLICY='1'; go test ./gen -run TestRealLayerPolicy
```

Update `realLayerResolution` for the new obligations and run that; do NOT
hand-edit `policy.json`. Then re-run the audit and confirm
`stale=0 new=0`, and update the entry count in
`gen/layer_real_policy_test.go`. Finally, delete the intermediate
`policy.audit.json` / `policy.next.json` (they are not committed).

Write `_schema/layers/LAYER<N>_REVIEW.md` (see the existing files) recording
provenance, the changed/added definitions, every compatibility decision and the
measured budgets. Add a review record to `_schema/layers/README.md`.

## 4. Regenerate

```console
go generate
go generate ./...
```

No manual formatting step — the generator canonicalizes (see "Things that
bite"). Verify with `git diff --stat`: only schema-driven generated files plus
`_schema/**` should change; there must be no unrelated formatting churn in
hand-written files.

Regeneration also rewrites `_schema/layers/audit/execution-plans.json`.

## 5. Re-lock the measured budgets

Several tests pin exact counts and intentionally fail when the schema changes.
Read each failure, confirm the new number is the real measurement, and update
the lock. Do not blindly accept. The usual suspects:

| File | What it locks |
| --- | --- |
| `gen/semantic/real_schema_test.go` | layer list, signature/same-ID/result-only/old-only counts, same-ID semantic variants |
| `gen/layer_conversion_test.go` | obligation counts by kind |
| `gen/layer_static_model_test.go` | projected families, rewrite/unavailable/obligation counts |
| `gen/layer_execution_plan_test.go` | sparse execution-plan counts, typed codec wires/budget, unprofiled wrapper invariants |
| `gen/layer_metadata_test.go` | generated profile list |
| `gen/layer_obligations_test.go`, `gen/layer_policy_template_test.go` | unresolved obligation counts |
| `gen/layer_rpc_model_test.go`, `gen/layer_wire_model_test.go` | RPC/route model expectations |
| `tlprofile/*_test.go` | canonical profile pair, per-layer wire oracles |

Rename the "…225ThroughNNN"-style tests to the new top layer and update any
`LAYER`/`ProfileCanonical` assertions. Add or extend a `tlprofile/layer<N>_test.go`
with wire oracles for the constructors the layer changed (especially retagged
request bodies and new `Update` drops).

### Hand-written follow-ons

A bump can also change or require hand-written code that no generator updates.
`go build ./...` is the check:

- **A method stops unpacking.** gotdgen generates an unpacked client method for
  a request with a single value field (`ChannelsJoinChannel(ctx, channel)`).
  Adding a second field — for example the optional `for_news` on
  `channels.joinChannel` in Layer 235 — switches the generated signature to
  `(ctx, *tg.ChannelsJoinChannelRequest)` and breaks every caller. Update the
  callers to pass the request struct.
- **A new cached query.** `telegram/query/internal/cachedgen` emits a
  `telegram/query/cached/queries.gen.go` entry for every client method
  whose result class is exactly a `NotModified` variant plus one value variant.
  When the value variant has no `Hash` field, the generated code calls a
  hand-written `computeHash`; add one to
  `telegram/query/cached/compute_hash.go` (mirror the existing ID-list
  hashers) or the package will not build.

## 6. Verify and ship

```console
go test ./gen/... ./cmd/gotdgen ./tlprofile -count=1
go test ./... -count=1
go vet ./gen/... ./cmd/gotdgen ./tlprofile
git diff --check
```

CI runs the full `go test ./...` suite, and the `gen` job in
`.github/workflows/lint.yml` runs `make generate` followed by
`git diff --exit-code`, so a stale generated tree fails CI. The `gen` suite
builds a model per exact
profile, so it scales with the layer window: a `-race` run that was ~21m at ten
profiles exceeds the old budget at twelve. The `test` job's `--timeout` is
per-matrix in `.github/workflows/ci.yml`; if the `-race` job times out, raise
its `timeout` (`-race` needs roughly 3× the plain run). Commit with a
Conventional Commit such as
`feat(protocol): upgrade canonical schema to Layer NNN`, one focused PR. The
commit body records provenance (commit, blob, SHA-256), the changed constructors,
the compatibility decisions, and the re-measured budgets.
