# CI/CD Pipeline

The CI pipeline runs on every pull request and merge-queue entry. Pushes to
`main` run `ci-smoke.yml` instead: the merge queue already ran the full suite
on the merged result, and release-please waits on that smoke succeeding.
**All checks must pass.**

## Light PR runs, full suite in the queue

A pull request runs lint, typecheck, unit tests, the required security scans,
build verification and the PR title/body lint. `race` (the race detector) and `e2e`
(browser tests and smoke) run only in the merge queue, so a PR gets feedback
sooner and the full suite still runs once, on the exact commit that lands.

- On a PR those jobs show as skipped, and `CI Complete` treats a skip as success.
- In the merge queue `CI Complete` requires them to have succeeded. A skip there
  fails it, so a broken `if:` cannot let code land untested.
- To run the full suite on a PR, add the `full-ci` label before pushing (the
  label is read from the event, so an already-running workflow does not pick it
  up), or dispatch the workflow on the branch:
  `gh workflow run ci.yml --ref <branch>`. A dispatch checks the parent commit,
  so it is the thing to use for a change that touches CI itself.

## GitHub Actions Workflows

### ci.yml - Main CI Pipeline

| Job | Description | Checks |
| --- | --- | --- |
| `changes` | Changed-path filter | Shared `ci-changes.yml`; every expensive job keys its `if:` off this |
| `build-ui` | Build verification + UI artifact | The run's one UI build: `make build` from a clean checkout, asserts `uiBuildHash` is embedded, uploads the bundle for the E2E daemon and Windows service test |
| `backend` | Go checks | Shared `ci-backend.yml`: build, vet, gofmt, golangci-lint, buf lint, `make check-generated`, coverage floor; macOS and Windows included |
| `race` | Go race detector | Shared `ci-race.yml`: `go test -race ./...` |
| `govulncheck` | Go vulnerability scan | `govulncheck` (hard gate), local |
| `frontend` | React/TS checks | Shared `ci-frontend.yml`: Biome, Vitest coverage, `tsc --build`, token discipline (no bundle; `build-ui` owns it) |
| `e2e` | Browser tests | Shared `ci-e2e.yml`: Playwright chromium + webkit, sharded, against `trellisd-e2e` |
| `i18n` | Internationalization | Fleet-shared i18n validator, local job |
| `quality` | Code quality gates | banned vocabulary, file-size ratchet, output escaping, theme contract |
| `release-notes` | Release PR gate | a release PR's changelog lists every commit it would tag (merge queue only) |
| `workflow-lint` | Workflow lint | actionlint and zizmor, local |
| `storybook` | Component interactions and a11y | Shared `ci-storybook.yml` |
| `docs-quality` | Markdown gate | `markdownlint-cli2` over the **whole** tree |
| `phone-width` | Phone width | Reusable 390x844 gate |
| `security` | Security scans | npm audit, gitleaks, Trivy |
| `dependency-review` | New dependency advisories | Reusable; pull requests only |
| `ci-conformance` | Fleet CI conformance | Reusable, from `MustardSeedNetworks/.github` |
| `codeql-alert-gate` | CodeQL alert gate | Fails on open High/Critical alerts |
| `ci-complete` | Aggregate gate | The required status check, local so the name stays `CI Complete` |

`changes`, `backend`, `race`, `frontend`, `storybook`, and `e2e` call
`MustardSeedNetworks/.github` at one release commit.
apt-install and flake-budget are pinned inside those workflows. This repo does
not vendor them.

Jobs that stay in this file, because those six workflows do not implement
them: `build-ui` (the bundle the E2E daemon embeds), `quality`, `security`,
`govulncheck`, `workflow-lint`, `i18n`, `docs-quality`, `build` (the `make
build` contract), `phone-width`, and the existing reusable callers
`dependency-review`, `ci-conformance`, and `codeql-alert-gate`. `ci-complete`
stays here too. macOS cgo confinement and the `CGO_ENABLED=0` build run inside
the shared backend's macOS test command. The shared Windows golangci-lint job
is off (`lint-windows: false`): this repo has not gated that pass in CI.
`make lint` still runs it locally.

Trellis has no C dataplane, so it carries no `c-lint` job. It has everything
else the fleet runs: E2E, Storybook, i18n, the markdown gate, build
verification and a `ci-complete` aggregate.

Every job except `quality`, `security`, `dependency-review`,
`ci-conformance` and `codeql-alert-gate` is gated on `changes`. `quality` stays
ungated because it is the job that reads `.md` content (the banned-vocabulary
policy), and `security` because gitleaks and Trivy scan the whole tree — a
secret pasted into a `.md` must not skip them. seed gates neither. On a `merge_group` event every filter
reports true and the full suite runs — the queue exists to test the merged
result, and there is no PR base there to diff against.

The markdown gate lints the **whole tree**, not just the changed files as
seed's and niac-go's do. Those repos scope to changed files because they carry
hundreds of pre-existing violations to ratchet down; this tree was cleared
outright, so a changed-files scope would only let new debt in through an
untouched file.

### Other Workflows

| Workflow | Purpose |
| --- | --- |
| `ci-smoke.yml` | Main-branch smoke. The success `release-please.yml` waits for; not the full suite |
| `codeql.yml` | CodeQL security analysis (Go, JS/TS) |
| `dead-code.yml` | Weekly dead code detection |
| `docs-link-check.yml` | Weekly external link check |
| `label-sync.yml` | Sync label definitions |
| `license-check.yml` | Verify dependency licenses |
| `main-retry.yml` | Retry a failed main run once (see the file header) |
| `merge-queue-ejection.yml` | Stop a PR the merge queue keeps ejecting |
| `pr-hygiene.yml` | PR and issue title lint, the PR body template, auto-labels (one job per rule) |
| `release-please.yml` | Automated version management and release PRs |
| `release.yml` | goreleaser release builds, macOS `.pkg` (signed, notarized), signing, provenance |
| `scorecard.yml` | OpenSSF Scorecard |
| `todo-tracker.yml` | Weekly TODO tracking |

## Workflow security

Two scanners cover `.github/workflows/` itself; run them locally before
pushing workflow changes:

```bash
actionlint -ignore 'SC2129' .github/workflows/*.yml
zizmor --min-severity high .github/workflows/
```

- **actionlint** — syntax, expression and shell errors inside `run:` blocks.
  `SC2129` is ignored as a pure style preference; every correctness rule
  stays on.
- **zizmor** (pinned 1.30.1) — Actions security scanner. **Blocks on High
  findings.** `release-please.yml` carries one `# zizmor: ignore[...]`
  comment (workflow_run trigger, justified inline) mirroring seed/stem/niac.

Permissions follow least privilege: workflows declare `permissions: {}` (or
`contents: read`) at the top level and grant scopes per job. `release.yml`
deliberately runs without npm caching, because its output is published and
attested and a restored cache entry could land inside a signed artifact; it
opts out by passing `cache: ""` to the shared `setup-node` composite action. The
`golangci-lint-action` step opts out too, with `skip-cache: true`: a restored
analysis cache reported two `nolintlint` findings that were not in the tree and
survived a re-run (seed#2511, fixed in seed#2538), and its key carries neither
`GOOS` nor the linter config, so passes analysing different trees would share
one entry. Trellis has a single Go lint step today; keep the flag on any that
are added, since a phantom finding cannot be told apart from a real one.

## The Node.js pin lives in one file

`.nvmrc` is the single source of truth for the Node version. Every workflow that
needs Node uses the shared `MustardSeedNetworks/.github/.github/actions/setup-node`,
and that composite reads
`.nvmrc` via `node-version-file` — it has **no `node-version` input**, so no
caller can override it and no second copy of the version can exist.

That input used to default to a literal, and it drifted: Renovate bumps the
manifests it can see and cannot see a default buried inside a composite, so CI
ran 26.7.0 against manifests demanding 26.8.1 and logged EBADENGINE on every
job for weeks. "Must stay in step" was the previous rule here, and a rule that
depends on someone remembering is not a mechanism.

The remaining pair that can disagree is `.nvmrc` and the `engines` field in
`package.json`. Making that a hard failure (`engine-strict=true`) is the obvious
next step and is deliberately **not** taken yet: Homebrew's newest `node` is
26.7.0, so 26.8.1 is not installable through the fleet's normal channel, and
turning the mismatch fatal would block local development in all four repos. See
the linked issue.

The npm version is still declared in the composite; `packageManager` in
`package.json` is what `engines` checks it against.

## Releases

release-please opens the release PR and arms it at most once a day: only
when the latest release is at least 20 hours old. Until then the PR keeps
accumulating merged changes.

To ship a security fix sooner, merge the release PR by hand once its checks
are green:

```bash
pr=$(gh pr list --head release-please--branches--main \
  --json number --jq '.[0].number')
gh pr merge --auto "$pr"
```

To hold a release, label the release PR `release: hold`; the daily arm step
then leaves it alone.

## CI Must Pass Before Merge

`main` is protected. Push a feature branch, open a PR, and let CI gate it:

```bash
gh pr create --fill
gh pr merge --auto
```

`main` uses a **merge queue**, which rejects `--squash` and `--delete-branch`
on `gh pr merge`: the queue owns the merge method. A queued PR reports
`BLOCKED` with an entry under `mergeQueue`, not `CLEAN`.

Fix issues locally first:

```bash
go build ./... && go vet ./... && go test -race ./... && gofmt -l .
cd ui && npm run lint && npm run test && npm run build && npm run test:e2e
```

## The Universal Build Contract

`internal/version` + `internal/api/embed_ui.go` implement the same
`/__version` contract as seed/stem/niac: `go build ./...` compiles against
the tracked `internal/api/ui/.gitkeep` stub (so bare CI builds don't need a
UI build first), but a real release always runs `ui/` through Vite first —
Vite writes straight into `internal/api/ui/` (see `ui/vite.config.ts`'s
`outDir`) — so the embedded `uiBuildHash` is non-empty and provable.
`release.yml`'s `build-ui` job does this before `goreleaser` runs.
