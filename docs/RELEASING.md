# Releasing

A release is a git tag `vX.Y.Z`. Pushing the tag runs
[`.github/workflows/release.yml`](../.github/workflows/release.yml), which:

1. runs the backend and frontend tests,
2. builds the `api` and `web` images for `linux/amd64` and `linux/arm64`,
3. pushes them to GitHub Container Registry:
   - `ghcr.io/swayamshreemohanty/guest-manager-api:X.Y.Z`, `:X.Y`, `:latest`
   - `ghcr.io/swayamshreemohanty/guest-manager-web:X.Y.Z`, `:X.Y`, `:latest`
4. creates a GitHub Release with generated notes and the upgrade command.

Installs then download these images instead of building from source.

## Checks on every push

[`.github/workflows/ci.yml`](../.github/workflows/ci.yml) runs on every branch push
and pull request: Go vet and tests, frontend lint, tests and build, and a test build of
both Docker images. It pushes nothing; only a `vX.Y.Z` tag publishes images.
Wait for it to be green on `main` before you tag.

## Make a release

```bash
git switch main && git pull                 # release from main
git tag -a v1.2.0 -m "v1.2.0"
git push origin v1.2.0
```

Follow it under **Actions → release**. Versioning follows [SemVer](https://semver.org):
bump the patch for fixes, the minor for features, the major for changes that need
manual steps on upgrade (write those steps in the release notes).

A tag with a suffix, e.g. `v1.3.0-rc.1`, is published as a pre-release: it gets
only its exact image tag, not `X.Y` or `latest`, and `guestctl update` never picks it.

To publish a tag again (e.g. after the workflow failed for a reason outside the
code), run the workflow by hand from **Actions → release → Run workflow** with the tag.
Never move or reuse a tag that was published: make a new patch release.

## Install and upgrade a release

```bash
git clone --branch v1.2.0 https://github.com/swayamshreemohanty/Guest-Manager.git guest-manager
cd guest-manager && sudo ./guestctl install
```

`install` on a release tag writes `APP_VERSION=1.2.0` to the env file and pulls
that release's images. Later:

```bash
sudo ./guestctl update          # newest release
sudo ./guestctl update 1.3.0    # a specific release (also used to go back)
```

`update` backs up, checks out the tag (so `docker-compose.yml` and `guestctl` match
the images), pulls the images and restarts. Database migrations run when the API starts.
Going back to an older release does not undo migrations: restore the backup that
`update` made if the older version cannot read the newer schema.

### Source mode

`APP_VERSION=dev` means the images are built from the checkout. That is what
`install` does on a checkout that is not on a release tag, or with `--build`, and
what `./guestctl rebuild` switches to. In source mode `update` without a version
pulls the branch and rebuilds; `update X.Y.Z` switches back to release images.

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
