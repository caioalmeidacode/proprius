#!/bin/sh
set -e
cd "$(dirname "$0")"
[ -f cmd/proprius/rsrc_windows_amd64.syso ] || go run tools/winres/main.go
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/Proprius.exe ./cmd/proprius
go run ./tools/sign -existing dist/Proprius.exe
echo "Done: dist/Proprius.exe"
