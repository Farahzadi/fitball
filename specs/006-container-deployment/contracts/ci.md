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
```

Only the `image` job adds `packages: write`. Personal tokens and repository secrets are never used. Registry login uses `secrets.GITHUB_TOKEN`.

## Jobs

| Job | Needs | Steps (summary) | Must fail when |
|---|---|---|---|
| `backend` | none | checkout → mise-action → `gofmt -l` empty → `go vet` → migrate the `fitball_test` service DB → `go test ./...` with `TEST_DATABASE_URL` | Format, vet or a test fails, or the store tests skip because the schema is missing |
| `frontend` | none | checkout → mise-action → `npm ci` → `npm run lint` → `npm run test` → `npm run build` | Any step fails |
| `checks` | none | Dockerfile `GO_VERSION`/`NODE_VERSION` equal `mise.toml`, and every `${VAR}` in `compose.yaml` appears in `.env.example` | There is a mismatch or a variable is missing |
| `image` | `backend`, `frontend`, `checks` | buildx → metadata → (login, not on PR) → build-push for `linux/amd64,linux/arm64` with gha cache | The build fails |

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
  type=raw,value=main,enable={{is_default_branch}}
  type=semver,pattern={{version}}
  type=semver,pattern={{major}}.{{minor}}
  type=raw,value=latest,enable=${{ startsWith(github.ref, 'refs/tags/v') }}
  type=sha,prefix=sha-,format=short
```

Build arguments passed to the Dockerfile: `VERSION=${{ steps.meta.outputs.version }}` and `COMMIT=${{ github.sha }}`.

## Guarantees

- A run where any test or check job fails never reaches `image`, so nothing is published (FR-015, FR-016, SC-005).
- A PR run never logs in to the registry and never pushes (FR-014, FR-019).
- Every published manifest carries OCI labels for source, revision and version (FR-017).
- A main merge produces a pullable image in under 15 minutes (SC-004). The target is under 8 minutes with a warm cache.
- Build logs contain no `.env` contents and no passwords (SC-007). The workflow never reads `.env`.
