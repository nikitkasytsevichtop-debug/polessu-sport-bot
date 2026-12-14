#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist
for arch in amd64 arm64; do
  GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "dist/bot-$arch" ./cmd/bot
done
install -m 755 deploy/install.sh dist/
install -m 644 deploy/polessu-bot.service README.md dist/
cd dist
chmod 755 bot-amd64 bot-arm64
sha256sum bot-amd64 bot-arm64 polessu-bot.service install.sh README.md > SHA256SUMS
tar -czf polessu-debian.tar.gz --transform='s,^,polessu/,' README.md install.sh polessu-bot.service bot-arm64 bot-amd64 SHA256SUMS
sha256sum polessu-debian.tar.gz > polessu-debian.tar.gz.sha256
