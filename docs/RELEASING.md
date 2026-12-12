# Releasing Mediarium

This page is for whoever publishes a new version. It assumes you have never made a release before. Nothing here happens by itself. A release is published only when you push a version tag (a git label such as `v2.1.0` on one commit).

## The short version

1. Put the new number in `VERSION`.
2. Move the `[Unreleased]` notes in `CHANGELOG.md` under a new heading with that number and today's date.
3. Commit, tag the commit `v` + the number, push the tag.
4. GitHub builds everything and publishes it. Check the result.

The rest of this page explains each step.

## What the version numbers mean

Mediarium uses [Semantic Versioning](https://semver.org/). A version has three numbers, **MAJOR.MINOR.PATCH**, for example `2.1.2`. The number tells people who upgrade how careful they need to be.

| Bump | When | Mediarium examples | Example |
|---|---|---|---|
| **PATCH** (third number) | Bug fixes only. Nothing new to learn, nothing to change on the user's side. | A release name that was read wrongly; a crash when an indexer returns an empty page; a subtitle saved with the wrong language code; a typo in the interface. | `2.1.2` to `2.1.3` |
| **MINOR** (second number) | New features that do not break anything that already works. Existing settings, API calls and databases carry on untouched. Reset PATCH to 0. | A new notification service; a new quality preset; a new optional setting; a new API endpoint; a new page in the app; a database migration that the app runs by itself on start. | `2.1.3` to `2.2.0` |
| **MAJOR** (first number) | A breaking change: the user has to do something, or something they built on top of Mediarium stops working. Reset MINOR and PATCH to 0. | Renaming or removing an environment variable or a volume path in the container; removing or changing the shape of an API endpoint that scripts may use; a database change that cannot be undone or needs a manual step; dropping support for a platform (for example linux/arm64). | `2.2.0` to `3.0.0` |

Rules of thumb:

- When in doubt between two, pick the bigger one. An unnecessary minor bump costs nothing. A breaking change hidden in a patch release breaks people's setups without warning.
- A release with both new features and bug fixes is a MINOR release. The biggest change decides.
- A MAJOR release needs an "Upgrading" note at the top of its changelog section. The note says exactly what users must do.
- Never reuse a number. If `2.1.3` went out broken, the fix is `2.1.4`, not a second `2.1.3`.

## Where the number lives

The `VERSION` file at the root of the repository holds the current version on one line, without a `v` in front:

```
2.1.0
```

Everything else reads that file:

- **Docker builds** (the `Dockerfile`) stamp it into the app when no `--build-arg VERSION=...` is given (the release workflow does pass it, taken from `VERSION`).
- **The release workflow** (`.github/workflows/release.yml`) checks that the tag you pushed is exactly `v` + `VERSION`, and stops the whole release if not. It also uses `VERSION` for the file names and the image tags.
- **A test** (`cmd/app/version_test.go`) fails if `VERSION` is not a valid semantic version. CI (the automatic checks) catches a typo before you tag.

A plain `go build` or `go run` without extra flags reports the version `dev`, so a developer's build never claims to be a release. The running version shows on the About page and at `GET /api/version`.

Only the git tag has a `v` in front: the file says `2.1.0`, the tag is `v2.1.0`, the Docker image is `2.1.0`.

## Cutting a release, step by step

The example releases version `2.1.0`. Use your own number instead.

1. **Make sure `main` is ready.** Everything you want in the release is merged, and the CI checks on `main` pass (build, tests, reference docs).

2. **Pick the number** using the table above. Look through the `[Unreleased]` section of `CHANGELOG.md`. Anything under "Removed", or anything that makes users change their setup, means MAJOR. Anything under "Added" means at least MINOR. Only "Fixed" means PATCH.

3. **Update `VERSION`** so it holds exactly `2.1.0` (one line).

4. **Update `CHANGELOG.md`.** Turn the unreleased notes into a release section and leave an empty `[Unreleased]` heading above it for the next round:

   ```markdown
   ## [Unreleased]

   ## [2.1.0] - 2026-10-15

   ### Added
   - ...everything that was under [Unreleased]...
   ```

   Read the notes once as a user would. They are what people see before they upgrade.

5. **Commit** both files together:

   ```bash
   git add VERSION CHANGELOG.md
   git commit -m "chore: release 2.1.0"
   ```

   Push the commit to `main` (or merge it through a pull request) and wait for CI to pass on it.

6. **Tag that commit and push the tag.** The tag must be `v` + `VERSION`:

   ```bash
   git tag -a v2.1.0 -m "Mediarium 2.1.0"
   git push origin v2.1.0
   ```

   The tag has to point at a commit that is on GitHub. If you work in a separate private repository and publish to GitHub from it, tag the published commit, not your private one.

7. **Watch the release run** under the repository's Actions tab, workflow "Release". It:
   - checks that the tag matches `VERSION` (and stops everything if not).
   - builds the web interface once.
   - builds the app for Linux (amd64, arm64). Each archive holds the licence, the install notes and the systemd files. A `sha256sums.txt` lists the checksums.
   - signs `sha256sums.txt` and adds `sha256sums.txt.sig`, if the `UPDATE_SIGNING_KEY` secret is set (see [Signing releases](#signing-releases)).
   - creates a GitHub Release named "Mediarium v2.1.0" with those files. The notes come from the version's section of `CHANGELOG.md`, with install steps on top (`tools/release-notes.sh`). A test build without a section gets GitHub's own list.
   - makes the list of everything the program is built from (an SBOM) and attaches it. It also records where each archive was built (see [Checking a release is genuine](#checking-a-release-is-genuine)).
   - builds the Docker image for linux/amd64 and linux/arm64 and pushes it to `ghcr.io` (and to Docker Hub, when its two secrets are set) with the tags `2.1.0`, `2.1` and `latest`.
   - builds the "full" image (with the Cloudflare helper), starts it as a test, and pushes it with the tags `2.1.0-full`, `2.1-full` and `latest-full` (see [The full image](#the-full-image-with-the-cloudflare-helper)).
   - signs both images and records where they were built.

8. **Check the result.** Open the GitHub Release page and check that the files are there. Pull the image and look at the version:

   ```bash
   docker pull ghcr.io/rdborg/mediarium:2.1.0
   docker run --rm -p 8264:8264 ghcr.io/rdborg/mediarium:2.1.0
   # then open http://localhost:8264/api/version
   ```

   You can paste the changelog section into the GitHub Release description, so both say the same.

### If something goes wrong

- **"The tag is v2.1.0 but VERSION says 2.0.0."** You tagged a commit without the `VERSION` change. Delete the tag (`git tag -d v2.1.0` and `git push origin :refs/tags/v2.1.0`), commit the `VERSION` change and tag again. Nothing was published, because the check runs first. If you protected the `v*` tags as described under [Protecting the signing key](#protecting-the-signing-key), GitHub refuses the delete until you lift that rule for a moment. It is best to leave a tag that was already pushed alone and use the next number instead.
- **A build step failed after the check.** Fix the problem on `main`. Then either delete and re-push the same tag (only if nothing was published yet) or release the next PATCH number.
- **A broken release went out.** Do not delete or replace it. Fix the problem and release the next PATCH number (`2.1.1`), with a "Fixed" note that says what was wrong.

## How users get the update

Nothing updates unless the person switches on an overnight install. Each release publishes three Docker tags. It publishes the same three again with `-full` added, for the image with the Cloudflare helper:

| Tag | Moves when | For people who want |
|---|---|---|
| `2.1.0` (`2.1.0-full`) | never | exactly this version, updating by hand |
| `2.1` (`2.1-full`) | a PATCH release of 2.1 comes out (`2.1.1`, `2.1.2`...) | bug fixes automatically, features when they choose |
| `latest` (`latest-full`) | any release, including MAJOR ones | always the newest (reading the changelog first) |

To update, a user changes the tag in their compose file if needed, then runs `docker compose pull && docker compose up -d`. The database updates itself on start, and they should back up `/config` first. See [INSTALL.md](./INSTALL.md#updating). Plain Linux programs are attached to each GitHub Release too, but they are not a supported install: see [PLATFORMS.md](./PLATFORMS.md).

The app also tells administrators about a new release. Once a day it reads the latest releases of this repository from the GitHub API and shows the first ten lines of the release notes, so write them for users. A signed release also gets an **Update now** button in the Docker images. So a release must carry its signature: see [Signing releases](#signing-releases). A pre-release is only offered to installs that already run a pre-release.

## Signing releases

Mediarium's **Update now** button installs a release only if the release carries a signature. The release workflow signs the checksum list (`sha256sums.txt`) and attaches the signature (`sha256sums.txt.sig`). The button only exists in the Docker images, on Linux. The app has the matching public key built in (`updatePublicKey` in `cmd/app/main.go`). So the app refuses a changed download, and a release that somebody else published.

One-time setup:

1. Make a key pair: `go run ./tools/signsums -generate`. It prints the private **seed** and the **public key**.
2. Put the seed in the repository secret `UPDATE_SIGNING_KEY` (GitHub: **Settings > Secrets and variables > Actions**). Keep a copy in your password manager. It is never written to a file in the repository, and the workflow only passes it to the signing step's environment.
3. Put the public key in `updatePublicKey` in `cmd/app/main.go` (a fork does the same, or builds with `-ldflags "-X main.updatePublicKey=..."`).

What the workflow does: after it creates `sha256sums.txt`, it runs `tools/signsums`. That tool refuses to sign when the key does not match the public key in `cmd/app/main.go`, so a wrong secret fails the release instead of publishing signatures nobody can verify. If `UPDATE_SIGNING_KEY` is not set, the workflow prints a warning and publishes the release **unsigned**. People can still update the normal way. The button is just not offered.

If you lose or replace the key, releases signed with the old key stop verifying against apps that carry the new public key, and the other way round. To rotate the key, publish a release whose app carries the new public key, signed by the old key (so existing installs accept it). Then sign later releases with the new key. If the private key leaks, remove the secret, make a new pair and release a new version by hand. Tell people to update the normal way.

### Protecting the signing key

Whoever gets the signing key can publish an update that every Mediarium install with **Update now** will run as code. So guard the key on the GitHub side too. Do this once, before the first release:

1. **Settings > Environments > New environment**, named `release` (the release job of the workflow already uses it). Move the `UPDATE_SIGNING_KEY` secret there from the repository secrets, so it is only handed to that job.
2. In the environment, under **Deployment branches and tags**, allow only tags that match `v*`. Add **Required reviewers** (you), so nothing signs without an approval click.
3. Go to **Settings > Rules > Rulesets**. Protect the tag pattern `v*`, so that only you can create, move or delete such tags. Also protect `main` (pull request required, no force pushes).
4. Give collaborators the *Triage* or *Write* role only when you must. Anyone who can change the workflow files on a tag you approve can read the key.
5. Leave "Allow GitHub Actions to create and approve pull requests" off, and keep the default workflow permissions on *Read repository contents*.

The workflows also pin every action to a full commit (with the version as a comment), and Dependabot updates those pins. So a moved tag of a third-party action cannot change what runs.

To check a release by hand, run `sha256sum -c sha256sums.txt`. It verifies the archives against the list. The signature is base64 of an ed25519 signature over the exact bytes of `sha256sums.txt`.

### Checking a release is genuine

From 4.0 on, every release also carries proof of where it was built. It is signed without a key that anyone has to keep. GitHub hands the workflow a short-lived Sigstore certificate that names this repository, the workflow and the tag. There is nothing to set up. The workflow has `id-token: write` and `attestations: write` for it.

- **The archives** have a build attestation (a signed record of where and how they were built), listed on the repository's **Attestations** page. Check one with the GitHub CLI:
  ```
  gh attestation verify mediarium_4.0.0_linux_amd64.tar.gz --repo rdborg/Mediarium
  ```
- **The SBOM** (the list of everything the program is built from, in SPDX JSON) is attached to each release as `mediarium-<version>.spdx.json`, made from the source with syft, and attested for every archive.
- **The Docker images** (normal and `-full`, the latter until its first weekly rebuild, see [The full image](#the-full-image-with-the-cloudflare-helper)) are signed with cosign and carry the same build attestation on ghcr.io:
  ```
  cosign verify ghcr.io/rdborg/mediarium:4.0.0     --certificate-identity-regexp '^https://github.com/rdborg/Mediarium/.github/workflows/release.yml@refs/tags/v'     --certificate-oidc-issuer https://token.actions.githubusercontent.com
  gh attestation verify oci://ghcr.io/rdborg/mediarium:4.0.0 --repo rdborg/Mediarium
  ```
  Each image also has BuildKit's own SBOM and build record inside: `docker buildx imagetools inspect ghcr.io/rdborg/mediarium:4.0.0 --format '{{ json .SBOM }}'`.

## Pushing a test build

`tools/push-update.sh` does these steps:

1. It builds the committed `HEAD` in Docker, using the repository's own `Dockerfile`, so the web interface is included.
2. It stamps in the version and the app-wide keys from the git-ignored `.env` (`TMDB_API_KEY`, `OPENSUBTITLES_API_KEY`, `TRAKT_CLIENT_ID`). They are passed to Docker through the environment and never printed.
3. It works out the SHA-256 checksum.
4. It uploads the program to an install that has **Allow updates pushed through the API** switched on.

The script is for the maintainer. Use it to test a build on a real install before a release, and for installs that cannot rebuild their container.

```bash
MEDIARIUM_API_KEY=<administrator API key> tools/push-update.sh http://192.168.1.10:8264
tools/push-update.sh --arch arm64 --version 2.1.1 --wait https://mediarium.example.com
tools/push-update.sh --no-upload          # only build; writes ./mediarium-<version>-<arch>
```

The API key comes from the environment (or a prompt). It is never stored in a file, and it is given to `curl` on its standard input so it does not show in a process list. `--force` lets the install accept the same or an older version. Only committed work is built.

The install must run from the Docker image (its entrypoint, the startup script, starts the pushed program), on Linux. See [INSTALL.md](./INSTALL.md#updating-without-rebuilding-the-container) for what the install checks and how to go back.

## Pre-releases

To let people try a version before it is final, release it with a suffix: `2.1.0-beta.1`, then `2.1.0-beta.2`, then `2.1.0-rc.1` ("release candidate"), and finally `2.1.0`. The steps are the same. `VERSION` holds `2.1.0-beta.1` and the tag is `v2.1.0-beta.1`.

A pre-release is handled differently in two ways:

- The GitHub Release is marked as a pre-release.
- The Docker images get **only** their exact tags (`2.1.0-beta.1` and `2.1.0-beta.1-full`). The `2.1`, `latest` and `-full` short tags are left alone, so nobody is moved onto a beta without asking for it.

In `CHANGELOG.md`, you can give a pre-release its own section, or leave the notes under `[Unreleased]` until the final release. Either is fine, as long as the final release's section lists everything.

## Checklist

Copy this into the release pull request or an issue:

```markdown
- [ ] `main` has everything for this release and CI is green
- [ ] Version picked: PATCH (fixes only) / MINOR (new features) / MAJOR (users must act)
- [ ] `VERSION` holds the new number, no leading "v"
- [ ] `CHANGELOG.md`: `[Unreleased]` notes moved under `## [X.Y.Z] - YYYY-MM-DD`, empty `[Unreleased]` left above
- [ ] MAJOR only: an "Upgrading" note says exactly what users must do
- [ ] Release commit pushed to `main`, CI green on it
- [ ] Tag `vX.Y.Z` created on that commit and pushed
- [ ] Release workflow finished: GitHub Release has all archives and `sha256sums.txt` and `sha256sums.txt.sig` (no warning about a missing signing key)
- [ ] Image `ghcr.io/rdborg/mediarium:X.Y.Z` pulls and `/api/version` reports `X.Y.Z`
- [ ] Stable release only: `X.Y` and `latest` point at the new image, and `X.Y.Z-full`, `X.Y-full` and `latest-full` exist too
```

## The full image (with the Cloudflare helper)

Every release also publishes `ghcr.io/rdborg/mediarium:<version>-full`, `:<major.minor>-full` and `:latest-full` (a pre-release only gets its exact `-full` tag). It comes from the `full` stage of the `Dockerfile` and is built on the official FlareSolverr image.

- The FlareSolverr version is pinned in the `FLARESOLVERR_IMAGE` line at the top of the `Dockerfile`, by version and digest (a digest is the image's unique fingerprint). To update it, pull the new image and copy its digest into that line. Then run `docker/smoke-full.sh` on a local build (`docker build --target full -t mediarium-full-test .`) and put the change in the changelog. Cloudflare changes its checks all the time, so read the FlareSolverr release notes first.
- The release job builds the image for amd64 first, runs `docker/smoke-full.sh` (both Mediarium and the helper must answer) and only then pushes amd64 and arm64.
- `.github/workflows/rebuild-full.yml` rebuilds the latest release's `-full` image every Monday with no cache. This picks up browser and system security fixes without a new Mediarium version. It runs the same smoke test first. The rebuilt image is a new image under the same tags. The rebuild does not sign it or record where it was built. So `cosign verify` and `gh attestation verify` work on a `-full` tag only until the first Monday after the release. The plain image is never rebuilt this way.
- The plain image (no `-full`) is unchanged and stays the default in the compose files.
