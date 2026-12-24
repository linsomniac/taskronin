# Plan I (packaging and release) — execution rulings

Plan: `docs/superpowers/plans/2026-11-22-taskronin-plan-i-packaging.md`.
Design: `docs/superpowers/specs/2026-11-22-packaging-design.md` (P).
Executed 2026-11-22 with Codex implementers and Claude reviewers (Opus for
the `tkr init` change, the release scripts, Nix, the workflows, the
documentation and the whole-branch review; Sonnet for the test-only task and
two scoped re-reviews). Reference project: `linsomniac/ipsak`.

## Sean's decisions

- License CC0-1.0; `tkr init` writes the Nix profile path into its units;
  module renamed to `github.com/linsomniac/taskronin` (all 2026-11-22).
- "Let's cut a 0.1.0 release and publish the packages": Claude pushes `main`,
  waits for green CI, then pushes `v0.1.0` directly, with no release
  candidate. This permission covers the 0.1.0 release only.

## Rulings

- R-I1: architectures are amd64 and arm64. 32-bit ARM is out because CI
  cannot test it natively. Open for Sean (P§3.1).
- R-I2: P§6 uses a fixed list of five Nix profile directories and never
  consults `PATH`. Both design reviewers showed that a `PATH` search could
  pick a directory another account controls, a `result/bin` link or a
  numbered generation. A `tkr` kept anywhere else is refused; an override
  flag is open for Sean.
- R-I3: the rule applies whenever units are written, including
  `--units-only --no-systemd`, and the binary path is checked against the
  unit path rule before the database exists.
- R-I4: the release workflow has two jobs, unlike ipsak. `build` runs
  project code with read-only rights; `publish` holds the write and signing
  rights, checks out nothing, attests, then creates the release. Nothing is
  public before every check and the attestation have passed.
- R-I5: the build pins GoReleaser to the pushed tag
  (`GORELEASER_CURRENT_TAG`) and checks the six artifact names against it.
  With two tags on one commit GoReleaser otherwise built the other one.
- R-I6: `THIRD_PARTY_LICENSES.txt` is committed and `make check` fails when
  it is stale, so tarballs, the Debian package and the Nix package ship one
  reviewed file. ipsak's Nix package ships no notices.
- R-I7: archive entries carry explicit modes. Without them the tarball bytes
  followed the builder's umask.
- R-I8: the Debian file name carries the tag's version text unchanged;
  GitHub rewrites `~` in asset names, which would break `checksums.txt`.
- R-I9: the smoke test runs in `debian:stable`, not `-slim`, which discards
  `/usr/share/doc`.
- R-I10: the Nix package skips the Go suite and stays unwrapped (the init
  rule matches the executable's base name).
- R-I11: `ubuntu-latest` is kept, as in ipsak. It is Ubuntu 26.04 today; the
  suite passes in 24.04 and 26.04 containers laid out like a runner.
- R-I12: release notes come from `docs/release-notes/<version>.md` when it
  exists (as in apt-cacher-ultra). `0.1.0.md` was written by Claude.
- R-I13: stricter attestation flags are not shown in the README; it points
  at `gh attestation verify --help`.
- R-I14: the ARM test job runs without the race detector, and the amd64 race
  runs use `GOFLAGS=-p=2`. The first two CI runs on GitHub failed only in the
  ARM race job: once on a two-second test wait (fixed in the tests), then with
  "writer is busy" in two password tests, because Argon2 under `-race` on
  that runner exceeds the service's fixed 15-second operation budget. Race
  detection does not depend on the architecture and stays on amd64.

## Review outcomes

Design: two rounds (Opus and Codex, then a scoped Opus re-review). Round one
said "fix first" with three Critical findings (the `PATH` search, the
Debian slim image, uncommitted prerequisites); round two found the sibling
tag defect (R-I5). All were fixed in the design before any task started.

Tasks: no Critical findings. Important findings, all fixed: a relative
`HOME` or `XDG_STATE_HOME` could put a relative `ExecStart` into the unit
(Task 1); tarball bytes depended on the umask (Task 3). One test,
`TestUnitsVerify`, depended on the developer's login session and was fixed
(Task 2). Tasks 4, 5 and 6 were approved on first review.

Whole-branch review: "ship", six Minor findings. One fix wave applied them
together with the Minor findings carried from the tasks.

## Release 0.1.0 (2026-11-23)

Claude pushed `main` and, once CI was green on `95b725c`, the tag `v0.1.0`.
CI needed three runs: the first two failed only in the arm64 race job
(R-I14). The release workflow passed on its first tag run (build 18.5
minutes, publish 8 seconds).

Checked from outside afterwards: all six assets present; `sha256sum -c
checksums.txt` passes; `gh attestation verify` passes for all five artifacts
(signer `release.yml` at `refs/tags/v0.1.0`); the published `.deb` and
tarball pass `scripts/package-smoke.sh` in `debian:stable`; a rebuild on the
workstation reproduces both tarballs and both `.deb` files byte for byte
(the source tarball has identical contents and different gzip bytes);
`go install …/cmd/tkr@v0.1.0` works and reports `dev`;
`nix build github:linsomniac/taskronin/v0.1.0#taskronin` builds. The arm64
`.deb` was smoke-tested on GitHub's ARM runner in CI, not from the published
release.

Dependabot opened its first pull request (a patch bump of the Nix installer
action) minutes after the workflows landed; it is Sean's to merge.

## Follow-up (2026-11-23)

Tag protection: Sean chose a single ruleset in which the repository admin can
bypass every rule, over the stricter variant that would have blocked moving
and deleting a release tag for everyone. Ruleset "Release tags" (id 27926974)
covers `refs/tags/v*` with the creation, update and deletion rules and one
bypass actor, the repository admin role. It was created from
`.github/rulesets/release-tags.json`, and the live setting matches that file.

Tested on GitHub with a temporary ruleset of the same rules on
`refs/tags/ruleset-test-*` and a throwaway tag, so the real ruleset was never
loosened. Without a bypass actor, creating, moving and deleting the tag were
each refused. With the admin bypass, creating and deleting it succeeded with
the "Bypassed rule violations" notice. The temporary ruleset and the tag are
gone, and the one CI run the tag started was cancelled. Not tested: a push by
a real non-admin actor such as a workflow token, and an admin moving a tag.

Dependabot pull request #1 (`cachix/install-nix-action` v31.11.2 to
v31.11.5): the new SHA matches the upstream tag, and upstream changed only
the installer script (Nix 2.35.3 to 2.35.6 and the order of two defaults).
Its `Nix` and `Nix (arm64)` jobs pass with the new version. Its
`Test (arm64)` job is red because the branch starts from `8e6f609`, before
the test timing fix; it fails in the test that `f26bb58` fixed. Dependabot
did not act on a rebase request. The `gh` token has no `workflow` scope, so
GitHub refused to update the branch through it. The merge is left to Sean.

The design's table of pinned actions now says that it records the pins at
design time and that the workflow files are the authority.

Review of the ruleset file and the documentation (Opus): "ship", no Critical
or Important findings. Its Minor findings were applied: `docs/releasing.md`
shows how to read and update the live ruleset, quotes both lines git prints
on an admin's tag push, and warns against giving a workflow an admin's token.

## Follow-up (2026-12-24): leftovers closed for 0.1.1

Sean asked for the leftovers below, Dependabot pull request #2 and a 0.1.1
release.

- A `go install` build now takes its version from Go's build information
  when `-ldflags` set none (`internal/buildinfo`). A tagged build prints the
  tag without its `v`, as a release does. It has no VCS data, so the commit
  is empty and the line reads `tkr 0.1.1 ()`. The output format is unchanged.
- `release.yml` has a `smoke-arm64` job between `build` and `publish`. It
  runs `make package-smoke` on an ARM runner against the artifact that will
  be published, with read-only rights.
- `Service.ChangePassword` used the constant 15-second budget, so
  `Options.OpBudget` could not raise it. `Service.UpdateSettings`, which
  verifies a password, had the same fixed budget. Both now use the budget
  rule of the ordinary runner, and the service tests that change a password
  with real Argon2 opt into two minutes with `testutil.SlowHashBudget`.
  Production constructors leave the option at zero, so the server's budget
  is still 15 seconds. No cheaper Argon2 path was added. Backup maintenance
  keeps the constant; it hashes nothing. Tests that start a real server
  (`internal/server`, `internal/cli`, `internal/offline`) run production
  defaults and are not covered; they keep relying on `GOFLAGS=-p=2` in the
  amd64 race runs (R-I14).
- A `go install` build is compiled by the installer's own toolchain: the
  `toolchain` line in `go.mod` does not apply to `go install pkg@version`.
  The final review installed a scratch `v0.1.1` with Go 1.27.4 and got a
  Go 1.27.4 binary. The release notes and the README say to use a current
  Go.
- Final review (Opus): "ship", no Critical findings. Its one Important
  finding (the `go install` toolchain caveat) and its Minor findings
  (`UpdateSettings`, a contradictory-looking pair of release-note bullets,
  the stale design statements) were applied.
- Dependabot pull request #2 (`actions/setup-go` v7.0.0 to v7.1.0,
  `cachix/install-nix-action` v31.11.2 to v32.1.0) is merged. Both SHAs match
  the upstream tags. The Nix action's major version drops Intel macOS and
  checks the installer's SHA-256. Pull request #1 was closed, superseded by
  #2. A separate commit moves the Nix action to v32.1.1, whose Nix 2.36.1
  fixes downloads that stall with libcurl 8.24.
- `nixos-unstable` still carries Go 1.27.4 on 2026-12-24, so the Nix build
  does not have the Go 1.27.5 standard library fixes yet. The release notes
  say so.

## Left for Sean

- Whether "linux arm" meant 32-bit ARM as well (R-I1). Not added in 0.1.1.
- An explicit `tkr init` override for a `tkr` kept outside the standard Nix
  profiles (R-I2). Sean will say if he needs it.
- Update `flake.lock` once `nixos-unstable` carries Go 1.27.5 or later.
- The source tarball and the repository include `description`,
  `initial_prompt` and `docs/superpowers`; they hold no secrets.
