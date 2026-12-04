#!/bin/sh
# Builds "NL Event Timer.exe" (Windows x64) from Linux, macOS or Windows (Git Bash).
# Needs Go 1.24+. All dependencies are vendored in third_party/.
set -e
cd "$(dirname "$0")"
VERSION=0.6.1.0
go test -count=1 .
go run ./tools/mkres assets/icon "$VERSION" rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui" -o "dist/NL Event Timer.exe" .
echo "Built dist/NL Event Timer.exe"
