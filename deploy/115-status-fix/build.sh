#!/usr/bin/env bash
set -euo pipefail

repo=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
revision=$(git -C "$repo" rev-parse HEAD)
short_revision=${revision:0:8}
image="browsercopilot/openlist:v4.2.5-115-status-fix-${short_revision}"
out="$repo/build/115-status-fix/$short_revision"
cache="${XDG_CACHE_HOME:-$HOME/.cache}/openlist-build"
frontend_revision="${FRONTEND_REVISION:?Set the committed task-refresh frontend revision}"
frontend_sha="${FRONTEND_SHA256:?Set the task-refresh frontend archive SHA256}"
archive="${FRONTEND_ARCHIVE:?Set the task-refresh frontend archive path}"
[[ "$frontend_revision" =~ ^[0-9a-f]{40}$ && "$frontend_sha" =~ ^[0-9a-f]{64}$ ]]
builder=golang@sha256:699337d620559a59b4a2bb298ad59611e535d2ee755a34cf2d2a98f37578dc80

if [[ -n $(git -C "$repo" status --porcelain --untracked-files=no) ]]; then
  echo 'Commit tracked source changes before building a traceable release.' >&2
  exit 1
fi
mkdir -p "$out/src" "$out/bin" "$cache/go-mod" "$cache/go-build"
printf '%s  %s\n' "$frontend_sha" "$archive" | sha256sum --check --status
git -C "$repo" archive HEAD | tar -xf - -C "$out/src"
tar --no-same-owner -xzf "$archive" -C "$out/src/public/dist"
test -f "$out/src/public/dist/index.html"
docker run --rm --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e GOPATH=/go -e GOCACHE=/cache -e GOMAXPROCS=4 -e CGO_ENABLED=0 \
  -e GOOS=linux -e GOARCH=amd64 \
  -v "$out/src:/src:ro" -v "$out/bin:/output" \
  -v "$cache/go-mod:/go" -v "$cache/go-build:/cache" -w /src "$builder" \
  go build -mod=readonly -p 4 -trimpath -tags=jsoniter \
    -ldflags="-s -w -X github.com/OpenListTeam/OpenList/v4/internal/conf.Version=v4.2.5-115-status-fix.2 -X github.com/OpenListTeam/OpenList/v4/internal/conf.WebVersion=v4.2.5-task-refresh-${frontend_revision:0:8} -X github.com/OpenListTeam/OpenList/v4/internal/conf.GitCommit=$revision" \
    -o /output/openlist .
docker build --build-arg "SOURCE_REVISION=$revision" --build-arg "FRONTEND_REVISION=$frontend_revision" \
  -f "$repo/deploy/115-status-fix/Dockerfile" -t "$image" "$out/bin"
docker image inspect "$image" --format '{{.Id}}' > "$out/image-id.txt"
printf '%s\n' "$image" > "$out/image-tag.txt"
printf '%s\n' "$frontend_revision" > "$out/frontend-revision.txt"
printf '%s\n' "$frontend_sha" > "$out/frontend-archive-sha256.txt"
printf 'Built %s\nArtifacts: %s\n' "$image" "$out"
