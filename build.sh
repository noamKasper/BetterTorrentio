#!/bin/sh
# Builds the installers in dist/. Needs only git and Docker.
# Usage: ./build.sh [stremio-web version]     STREMIO_WEB=path uses another clone.
set -eu

root=$(cd "$(dirname "$0")" && pwd)
version=${1:-v5.2.0}
upstream=${STREMIO_WEB:-$root/../stremio-web}
work=$root/.build

if [ ! -e "$upstream" ]; then
    git clone --filter=blob:none https://github.com/Stremio/stremio-web.git "$upstream"
fi
commit=$(git -C "$upstream" rev-parse --verify "$version^{commit}") || {
    echo "Unknown version $version. Run: git -C \"$upstream\" fetch --tags" >&2
    exit 1
}
echo "Building stremio-web $version ($commit)"

# Only .build and generated files are replaced. The stremio-web clone is only read.
rm -rf "$work"
mkdir -p "$work/context/source" "$work/web" "$root/dist"
git -C "$upstream" archive --output="$work/source.tar" "$commit"
tar -xf "$work/source.tar" -C "$work/context/source"
cp -R "$root/client/overlay" "$root/client/patches" "$root/client/tests" "$root/client/Dockerfile" "$work/context/"
docker build --output "type=local,dest=$work/web" "$work/context"
test -s "$work/web/index.html"

mkdir "$work/installer"
cp "$root"/installer/*.go "$root/installer/go.mod" "$work/installer/"
mkdir "$work/installer/web"
cp -R "$work/web/." "$work/installer/web/"
find "$work/installer/web" -name '*.map' -delete

docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOCACHE=/tmp/go-cache -e CGO_ENABLED=0 \
    -v "$work/installer:/src" -v "$root/dist:/dist" -w /src golang:1-alpine sh -euc '
        test -z "$(gofmt -l .)"
        go vet .
        go test .
        build() { GOOS=$1 GOARCH=$2 go build -trimpath -ldflags="-s -w" -o "/dist/bettertorrentio-$1-$2$3" .; }
        build linux amd64 ""
        build linux arm64 ""
        build windows amd64 .exe
        build windows arm64 .exe
        build darwin amd64 ""
        build darwin arm64 ""
    '
(cd "$root/dist" && sha256sum bettertorrentio-* > SHA256SUMS)
ls -lh "$root/dist"
