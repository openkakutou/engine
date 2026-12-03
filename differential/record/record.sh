#!/usr/bin/env bash
# Records the Ikemen GO reference trace of match folders (docs/differential.md).
#
#   differential/record/record.sh -w WORKDIR MATCHDIR...
#
# Run it from the engine repository root. It needs gh (logged in), docker, go,
# unzip and sha256sum. For each match folder it writes ikemen.jsonl and
# ikemen.commit (two lines: the nightly's commit, and the SHA-256 of the zip
# used). It touches nothing else of the folder.
set -euo pipefail

usage() {
	echo "usage: $0 -w WORKDIR MATCHDIR..." >&2
	exit 2
}

work=""
while getopts "w:" opt; do
	case "$opt" in
	w) work="$OPTARG" ;;
	*) usage ;;
	esac
done
shift $((OPTIND - 1))
[ -n "$work" ] && [ $# -gt 0 ] || usage

repo="$(pwd)"
record_dir="$repo/differential/record"
reference="$repo/testdata/reference"
image="ikemen-record"
mkdir -p "$work"
work="$(cd "$work" && pwd)"

# Which commit the nightly is, read before the download so that a nightly
# published in between shows as a mismatch of the checksums, not as a wrong
# commit.
commit="$(gh release view nightly -R ikemen-engine/Ikemen-GO --json targetCommitish --jq .targetCommitish)"

# Download the nightly build and check it against the release's checksums.
download="$work/download"
mkdir -p "$download"
gh release download nightly -R ikemen-engine/Ikemen-GO --clobber --dir "$download" \
	-p Ikemen_GO-dev-linux.zip -p SHA256SUMS.txt
(cd "$download" && grep ' \*\?Ikemen_GO-dev-linux.zip$' SHA256SUMS.txt | sha256sum --check -)
zip_sha="$(sha256sum "$download/Ikemen_GO-dev-linux.zip" | cut -d' ' -f1)"

# Unpack a fresh copy of Ikemen GO.
ikemen="$work/ikemen"
rm -rf "$ikemen"
mkdir -p "$ikemen"
unzip -q "$download/Ikemen_GO-dev-linux.zip" -d "$ikemen"
chmod +x "$ikemen/Ikemen_GO_Linux"

# The characters, and the common data: the states kfm.def's stcommon names,
# and the Tag mode's states, commands and constants, which the engine loads
# from testdata/reference too.
mkdir -p "$ikemen/chars"
cp -r "$reference/chars/." "$ikemen/chars/"
cp "$reference/common1.cns" "$ikemen/data/common1.cns"
cp "$reference/common1.cns.zss" "$ikemen/data/common1.cns.zss"
cp "$reference/tag.zss" "$reference/common.cmd" "$reference/common.const" "$ikemen/data/"
mkdir -p "$ikemen/external/mods"
cp "$record_dir/okdiff.lua" "$ikemen/external/mods/okdiff.lua"

docker build -q -t "$image" "$record_dir" >/dev/null

for match in "$@"; do
	match="$(cd "$match" && pwd)"
	# The characters and stage to run, after checking that the stage's bounds
	# and start positions and the fight.def's round timings are the match's.
	# A team match also has p3, p4, tmode1 and tmode2: each of its partners
	# reads its own replay controller (-pN.input N), where Ikemen GO's default
	# is the pad of the partner's side (main.lua:1074-1080).
	p1="" p2="" stage=""
	team=()
	while IFS== read -r key value; do
		case "$key" in
		p1) p1="$value" ;;
		p2) p2="$value" ;;
		p3 | p4) team+=("-$key" "$value" "-$key.input" "${key#p}") ;;
		tmode1 | tmode2) team+=("-$key" "$value") ;;
		stage) stage="$value" ;;
		esac
	done < <(cd "$repo" && go run ./cmd/ikemen-trace setup -match "$match" -ikemen "$ikemen")
	[ -n "$p1" ] && [ -n "$p2" ] && [ -n "$stage" ] || { echo "$match: ikemen-trace setup gave no p1, p2 and stage" >&2; exit 1; }

	frames="$(cd "$repo" && go run ./cmd/ikemen-trace replay -match "$match" -out "$work/match.replay")"

	stdout="$work/$(basename "$match").stdout"
	# Xvfb is started by hand: xvfb-run hung in this image. A build that
	# cannot start (a missing library, an error dialog) would wait forever:
	# the run is capped inside the container, where the timeout reaches it.
	docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp \
		-v "$ikemen:/ikemen" -v "$work/match.replay:/match.replay:ro" \
		-w /ikemen \
		-e OK_REPLAY=/match.replay -e LIBGL_ALWAYS_SOFTWARE=1 -e SDL_AUDIODRIVER=dummy -e LD_LIBRARY_PATH=lib \
		-e DISPLAY=:99 \
		"$image" \
		bash -c 'Xvfb :99 -screen 0 1280x720x24 >/dev/null 2>&1 & sleep 1; exec timeout 600 ./Ikemen_GO_Linux "$@"' ikemen \
		-p1 "$p1" -p2 "$p2" ${team[@]+"${team[@]}"} -p2.color 2 -s "$stage" \
		-rounds 1 -debugdump -nosound -windowed -loadmotif 1 >"$stdout"
	grep -q '^IKEMEN_DUMP:' "$stdout" || { echo "$match: Ikemen GO printed no frame, see $stdout" >&2; exit 1; }

	(cd "$repo" && go run ./cmd/ikemen-trace extract -in "$stdout" -out "$match/ikemen.jsonl" -frames "$frames")
	printf 'commit %s\nzip-sha256 %s\n' "$commit" "$zip_sha" >"$match/ikemen.commit"
	echo "recorded $match (Ikemen GO $commit)"
done
