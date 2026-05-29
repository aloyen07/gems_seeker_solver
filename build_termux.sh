#!/usr/bin/env bash
# build_termux.sh — cross-compile Gem Seeker Solver for Termux (Android, 64-bit ARMv8-A)
#
# Requirements on the host machine:
#   Go 1.21+ installed and on PATH
#
# Usage:
#   ./build_termux.sh            # produces ./gemssolver-termux
#   ./build_termux.sh -o myname  # custom output name

set -euo pipefail

OUTPUT="gemssolver-termux"

# Parse optional -o flag
while getopts "o:" opt; do
  case $opt in
    o) OUTPUT="$OPTARG" ;;
    *) echo "Usage: $0 [-o output]" >&2; exit 1 ;;
  esac
done

echo "==> Checking Go installation..."
go version

echo "==> Building for Android/ARM64 (ARMv8-A, Termux)..."
GOOS=android GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o "$OUTPUT" .

SIZE=$(du -sh "$OUTPUT" | cut -f1)
echo ""
echo " Done: $OUTPUT  (${SIZE})"
echo ""
echo "Transfer to device, e.g.:"
echo "  adb push $OUTPUT /data/local/tmp/"
echo "  adb shell chmod +x /data/local/tmp/$OUTPUT"
echo ""
echo "Or via scp into Termux home:"
echo "  scp $OUTPUT user@phone:/data/data/com.termux/files/home/"
echo ""
echo "Run on device:"
echo "  ./$OUTPUT < input.txt"

