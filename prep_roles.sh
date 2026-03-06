#!/bin/bash
set -e

# Configuration
WORKSPACE_ROOT=$(pwd)
DASHBOARD_DIR="$WORKSPACE_ROOT/worlds/dashboard"
OVERSEER_DIR="$WORKSPACE_ROOT/worlds/overseer"
ROLE_FILES_DIR="$WORKSPACE_ROOT/ludus/gcrp_oob_dashboard/files"

echo "### [1/3] Building React Dashboard ###"
cd "$DASHBOARD_DIR"
npm install
npm run build

echo "### [2/3] Building Go Binaries (Linux) ###"
cd "$WORKSPACE_ROOT/worlds" # Go mod is in worlds/
GOOS=linux GOARCH=amd64 go build -o "$ROLE_FILES_DIR/overseer" ./overseer/main.go
GOOS=linux GOARCH=amd64 go build -o "$WORKSPACE_ROOT/ludus/gcrp_worlds_river/files/river" ./river/main.go
GOOS=linux GOARCH=amd64 go build -o "$WORKSPACE_ROOT/ludus/gcrp_worlds_vat/files/vat" ./vat/main.go
GOOS=linux GOARCH=amd64 go build -o "$WORKSPACE_ROOT/ludus/gcrp_worlds_shaper/files/shaper" ./shaper/main.go

echo "### [3/3] Copying Dashboard Artifacts ###"
rm -rf "$ROLE_FILES_DIR/dashboard"
cp -r "$DASHBOARD_DIR/dist" "$ROLE_FILES_DIR/dashboard"

echo "### DONE ###"
echo "Artifacts are ready in: $ROLE_FILES_DIR"
