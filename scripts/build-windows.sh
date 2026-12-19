#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../pc"
mkdir -p ../dist
go mod verify
GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -o ../dist/Direct51.exe .
GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -o ../dist/MiBox-Shutdown.exe ./shutdown
printf '%s\n' 'Builds written to dist/'
