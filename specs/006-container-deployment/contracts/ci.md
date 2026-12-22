# Contract: GitHub Actions Workflow (`.github/workflows/ci.yml`)

## Triggers

```yaml
on:
  pull_request:
    branches: [main]
  push:
    branches: [main]
    tags: ['v[0-9]+.[0-9]+.[0-9]+']
```

Pre-release tags such as `v1.2.0-rc.1` do not match and publish nothing. Other branches are built only through their pull requests.

## Permissions and concurrency

```yaml
permissions:
  contents: read            # workflow default
concurrency:
  group: ci-${{ github.ref }}
  cancel-in-progress: ${{ github.event_name == 'pull_request' }}
  queue: ${{ github.event_name == 'pull_request' && 'single' || 'max' }}
```

- **Pull requests**: a newer push cancels the older run.
- **`main` and tags**: runs of the same ref go one at a time, in order, and a waiting run is never replaced (GitHub allows up to 100). Without `queue: max`, GitHub keeps only the newest waiting run, so a merge could end without an image. Running in order also stops an older build from overwriting a newer `main` tag.

Only the `image` job adds `packages: write`. Personal tokens and repository secrets are never used. Registry login uses `secrets.GITHUB_TOKEN`.

## Jobs

| Job | Needs | Steps (summary) | Must fail when |
|---|---|---|---|
| `backend` | none | checkout → mise-action → `gofmt -l` empty → `go vet` → migrate the `fitball_test` service DB → `go test ./...` with `TEST_DATABASE_URL` | Format, vet or a test fails, or the store or migration tests skip because the database or schema is missing |
| `frontend` | none | checkout → mise-action → `npm ci` → `npm run lint` → `npm run test` → `npm run build` | Any step fails |
| `checks` | none | `scripts/check-config.sh` (also `mise run check-config`): Dockerfile `GO_VERSION`/`NODE_VERSION` equal `mise.toml`, and every `${VAR}` in `compose.yaml`, including nested ones, appears in `.env.example` | There is a mismatch or a variable is missing |
| `image` | `backend`, `frontend`, `checks` | buildx → metadata → (login, not on PR) → build-push for `linux/amd64,linux/arm64` with gha cache and `provenance: mode=min` | The build fails |

The `backend` job's service container is `postgres:19-alpine` with the throwaway credentials `postgres/postgres` and the database `fitball_test`. They are not secrets.

## Publish rules

| Event | `push` | Tags |
|---|---|---|
| `pull_request` (same repo or fork) | `false` | none |
| `push` to `main` | `true` | `main`, `sha-<7>` |
| `push` tag `vX.Y.Z` | `true` | `X.Y.Z`, `X.Y`, `latest`, `sha-<7>` |

`metadata-action` configuration:

```yaml
images: ghcr.io/${{ github.repository }}
flavor: latest=false
tags: |
  type=raw,value=main,enable=${{ github.ref == 'refs/heads/main' }}
  type=semver,pattern={{version}}
  type=semver,pattern={{major}}.{{minor}}
  type=raw,value=latest,enable=${{ startsWith(github.ref, 'refs/tags/v') }}
  type=sha,prefix=sha-,format=short
```

Build arguments passed to the Dockerfile: `VERSION=${{ steps.meta.outputs.version }}` and `COMMIT=${{ github.sha }}`.

## One-time setup: make the package public

GHCR creates the package as private on the first publish, and `GITHUB_TOKEN` cannot change that. The maintainer opens the package's settings and changes its visibility to public (FR-027). GitHub does not allow changing it back. The workflow does not check visibility; [quickstart.md](../quickstart.md) does.

## Guarantees

- A run where any test or check job fails never reaches `image`, so nothing is published (FR-015, FR-016, SC-005).
- A PR run never logs in to the registry and never pushes (FR-014, FR-019).
- Every published manifest carries OCI labels for source, revision and version (FR-017).
- Once the package is public, a main merge or release tag produces an image anyone can pull in under 15 minutes (SC-004). The target is under 8 minutes with a warm cache.
- Build logs contain no `.env` contents and no passwords (SC-007). The workflow never reads `.env`.
