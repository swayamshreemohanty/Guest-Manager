# Releasing

A release is a git tag `X.Y.Z`, written without a `v` (for example `1.2.0`). Pushing the tag runs
[`.github/workflows/release.yml`](../.github/workflows/release.yml), which:

1. runs the backend and frontend tests,
2. builds the `api` and `web` images for `linux/amd64` and `linux/arm64`,
3. pushes them to GitHub Container Registry:
   - `ghcr.io/swayamshreemohanty/guest-manager-api:X.Y.Z`, `:X.Y`, `:latest`
   - `ghcr.io/swayamshreemohanty/guest-manager-web:X.Y.Z`, `:X.Y`, `:latest`
4. creates a GitHub Release with the notes from `CHANGELOG.md`, with `guestctl` and
   `docker-compose.yml` attached.

Installs then download these files and images instead of building from source.

## Checks (CI)

[`.github/workflows/ci.yml`](../.github/workflows/ci.yml) runs on pull requests into
`main` or a stable version branch (`v1.0.0`, `v1.1.0`, ...), and on pushes to them (that is, after a merge).
A push to a feature branch alone does not build; open a pull request to get the checks.
It runs Go vet and tests, frontend lint, tests and build, and a test build of
both Docker images. It pushes nothing; only an `X.Y.Z` tag publishes images.
Wait for it to be green on `main` before you tag.

## Make a release

```bash
git switch main && git pull
git tag -a 1.2.0 -m "1.2.0"
git push origin refs/tags/1.2.0
```

Branches: `main` is the latest code. A stable line lives on a version branch with a `v`
prefix, such as `v1.0.0` or `v1.1.0`, cut from `main` when you want to stabilise it; fixes
go there and are released from it. The branch has the `v`, the tag does not, so the two
names never clash:

```bash
git switch v1.1.0 && git pull
git tag -a 1.1.0 -m "1.1.0"
git push origin refs/tags/1.1.0
```

The tag is the bare version, with no `v`, and it must be pushed as a **tag**: a branch or a
GitHub Release alone does not start the workflow. (`guestctl update v1.2.0` is accepted
too; the `v` is ignored.)

Follow it under **Actions → release**. Versioning follows [SemVer](https://semver.org):
bump the patch for fixes, the minor for features, the major for changes that need
manual steps on upgrade (write those steps in the release notes).

A tag with a suffix, e.g. `1.3.0-rc.1`, is published as a pre-release: it gets
only its exact image tag, not `X.Y` or `latest`, and `guestctl update` never picks it.

To publish a tag again (e.g. after the workflow failed for a reason outside the
code), run the workflow by hand from **Actions → release → Run workflow** with the tag (for example `1.2.0`).
Never move or reuse a tag that was published: make a new patch release.

## Install and upgrade a release

Every release has two files attached: `guestctl` and `docker-compose.yml`. GitHub's
`releases/latest/download/<file>` address always points at the newest release, so the
install needs no git and no domain of your own:

```bash
curl -fsSL https://github.com/swayamshreemohanty/Guest-Manager/releases/latest/download/guestctl -o guestctl
chmod +x guestctl && sudo ./guestctl install
```

On a Mac run `./guestctl install` without `sudo`.

`install` asks GitHub for the newest release (`--version X.Y.Z` picks another), downloads
that release's `guestctl` and `docker-compose.yml` into `/opt/guest-manager` (a Mac:
`~/.guest-manager/app`), links `guestctl` into `/usr/local/bin` and continues from that copy,
so the downloaded file can be deleted. It writes `APP_VERSION=X.Y.Z` to the env file and
pulls that release's images. A pre-release is never "latest": ask for it with `--version`.

Later, `sudo guestctl update` moves to the newest release and `sudo guestctl update 1.3.0`
to a specific one (also used to go back).

`update`:

1. checks for free disk space, then downloads the release's two files (a missing release
   changes nothing),
2. backs up the database and media,
3. swaps in the new `guestctl` and `docker-compose.yml`, which then pull the new images
   and restart. Database migrations run when the API starts. If the images cannot be
   pulled, the old files come back and the install stays on the current release.

Going back to an older release does not undo migrations: restore the backup that
`update` made if the older version cannot read the newer schema.

Fork or mirror: `GUEST_REPO=owner/name` and `GUEST_GITHUB=https://host` change where
releases are looked up; `IMAGE_REGISTRY` (env file or environment) changes where images
come from. `GUEST_HOME`, `GUEST_CONF_DIR` and `GUEST_BIN_DIR` move the install folder, the
config folder and the PATH link.

### Source checkout (development)

In a clone of the repository `guestctl` works as before: `install` builds the images from
the checkout (`APP_VERSION=dev`), or pulls release images when the checkout is exactly on a
release tag. `./guestctl rebuild` switches to building; `update` without a version pulls the
branch and rebuilds, and `update X.Y.Z` checks out that tag and switches to release images.

## After the first release: make the images public

GHCR creates each package as **private** on its first push, even for a public
repository. Once, after the first release, make both public so servers can pull
without logging in: GitHub → your profile → **Packages** → `guest-manager-api`
(then `guest-manager-web`) → **Package settings** → **Change visibility** → Public.
Later releases keep that visibility.

Check from any machine with no login:

```bash
docker pull ghcr.io/swayamshreemohanty/guest-manager-api:1.0.0
```

If the repository is ever private again, servers need a one-time
`sudo docker login ghcr.io` with a token that has only the `read:packages` scope.

## Settings that used to need a rebuild

`BASE_PATH` and `BRAND_TITLE` are read when the `web` container starts, so one
image serves every install. Change them in the env file (or with
`guestctl domain`) and run `./guestctl restart`.

## Version numbers

- `guest-manager version` (in the api image) prints the release; the API logs it at start.
- The web container prints its version and base path in `./guestctl logs web`.
- `./guestctl version` prints the script version and the running `APP_VERSION`.
