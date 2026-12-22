#!/bin/bash
# Renders the Homebrew formula for a release: packaging/homebrew, laid out
# like the tap samuelb/homebrew-tap, with the version and the checksums of
# the release's archives filled in.
#
# Run by the Release workflow, which hands <out dir> to the tap's publish
# workflow.
#
# usage: scripts/stage-homebrew.sh <version> <checksums.txt> <out dir>
set -euo pipefail

if [ $# -ne 3 ]; then
	echo "usage: $0 <version> <checksums.txt> <out dir>" >&2
	exit 2
fi
version=${1#v}
checksums=$2
out=$3
template=$(cd "$(dirname "$0")/.." && pwd)/packaging/homebrew/Formula/cassetty.rb

edits=(-e "s/REPLACE_WITH_VERSION/$version/")
for target in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
	sha=$(awk -v name="cassetty_$target.tar.gz" '$2 == name { print $1 }' "$checksums")
	if ! [[ $sha =~ ^[0-9a-f]{64}$ ]]; then
		echo "$0: no checksum for cassetty_$target.tar.gz in $checksums" >&2
		exit 1
	fi
	edits+=(-e "s/REPLACE_WITH_$(tr '[:lower:]' '[:upper:]' <<<"$target")_SHA256/$sha/")
done

mkdir -p "$out/Formula"
sed "${edits[@]}" "$template" >"$out/Formula/cassetty.rb"
if grep -n REPLACE_WITH "$out/Formula/cassetty.rb" >&2; then
	echo "$0: placeholders left in $out/Formula/cassetty.rb" >&2
	exit 1
fi
