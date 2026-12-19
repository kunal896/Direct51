#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/../pc"
tmp=$(mktemp -d)
java -m jdk.compiler/com.sun.tools.javac.Main -d "$tmp" ../android/java/io/direct51/box/Wire.java ../tests/Peer.java ../tests/QueueCheck.java
java -cp "$tmp" io.direct51.box.QueueCheck
ffmpeg -loglevel error -y -i channels.ac3 -c copy -f spdif "$tmp/reference.iec"
java -cp "$tmp" io.direct51.box.Peer >"$tmp/log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; cat "$tmp/log"' EXIT
sleep 1
PEER=1 go test -buildvcs=false -v -count=1 ./...
wait "$pid"
cmp received.ac3 channels.ac3
cmp received.iec "$tmp/reference.iec"
echo "Raw stream and IEC 61937 output matched byte-for-byte."
rm received.ac3 received.iec
