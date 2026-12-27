#!/usr/bin/env bash
# Records the Ikemen GO reference trace of match folders (docs/differential.md).
#
#   differential/record/record.sh -w WORKDIR [-r RELEASE] [-o OUTDIR] [-g] MATCHDIR...
#
# Run it from the engine repository root. It needs gh (logged in), docker, go,
# unzip and sha256sum. RELEASE is a release of Ikemen GO by its tag: "v1.0.0",
# the reference and the default, another stable one, or "nightly". For each
# match folder it writes ikemen.jsonl and ikemen.commit (the release's commit,
# its tag when it is a stable one, and the SHA-256 of the zip used), in the
# folder, or in OUTDIR/<match> with -o. It touches nothing else of the folder.
#
# A match of testdata/collection is recorded into that store: its characters are
# copied from the collection (OPENKAKUTOU_COLLECTION), its trace is compressed, and
# content.sha256 and baseline.json are written too, but no baseline for a match
# the engine does not play tick for tick, which is a gap to look into: -g accepts it.
set -euo pipefail

usage() {
	echo "usage: $0 -w WORKDIR [-r RELEASE] [-o OUTDIR] [-g] MATCHDIR..." >&2
	exit 2
}

work=""
release="v1.0.0"
outdir=""
gap=()
gaps=""
while getopts "w:r:o:g" opt; do
	case "$opt" in
	w) work="$OPTARG" ;;
	r) release="$OPTARG" ;;
	o) outdir="$OPTARG" ;;
	g) gap=(-allow-gap) ;;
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
if [ -n "$outdir" ]; then
	mkdir -p "$outdir"
	outdir="$(cd "$outdir" && pwd)"
fi

# A nightly has the option -debugdump, which prints what the module returns; a
# stable release has not, and the module prints the frames itself.
zip="Ikemen_GO-$release-linux.zip"
dump="module"
# OK_DETAIL=0 in the environment leaves the helpers, projectiles, explods and sounds out of the trace.
detail="${OK_DETAIL:-1}"
if [ "$release" = "nightly" ]; then
	zip="Ikemen_GO-dev-linux.zip"
	dump="program"
fi

# Which commit the release is, read before the download so that a nightly
# published in between shows as a mismatch of the checksums, not as a wrong
# commit.
commit="$(gh release view "$release" -R ikemen-engine/Ikemen-GO --json targetCommitish --jq .targetCommitish)"

# Download the build and check it against the release's checksums.
download="$work/download/$release"
mkdir -p "$download"
gh release download "$release" -R ikemen-engine/Ikemen-GO --clobber --dir "$download" \
	-p "$zip" -p SHA256SUMS.txt
(cd "$download" && grep -E "[ *]${zip//./\\.}\$" SHA256SUMS.txt | sha256sum --check -)
zip_sha="$(sha256sum "$download/$zip" | cut -d' ' -f1)"

# Unpack a fresh copy of Ikemen GO.
ikemen="$work/ikemen"
rm -rf "$ikemen"
mkdir -p "$ikemen"
unzip -q "$download/$zip" -d "$ikemen"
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

# skipped_frames STDOUT: how many frames of the match the program skipped that can change it: those
# with a projectile, or less than 90 ticks after one, whose animation only moves on with a frame that
# is drawn. The first ticks are left out: no projectile exists while the match settles. Without the
# details of the trace, which tell the projectiles, every frame counts.
skipped_frames() {
	awk -F: '
		/^OKDIFF_TURN:/ { if (tick > 10 && tick < projectile + 90) skipped++; tick = $2 }
		/^OKDIFF_DRAWN:/ { tick = 0; drawn = $2 }
		/^IKEMEN_DUMP:/ && !/"pr":\[\]/ { projectile = (tick > drawn) ? tick : drawn }
		END { print skipped + 0 }' "$1"
}

for match in "$@"; do
	match="$(cd "$match" && pwd)"
	trace="ikemen.jsonl"
	store=""
	case "$match" in
	"$repo"/testdata/collection/*) store=1 trace="ikemen.jsonl.gz" ;;
	esac
	(cd "$repo" && go run ./cmd/ikemen-trace install -match "$match" -ikemen "$ikemen")
	# The characters and stage to run, after checking that the stage's bounds
	# and start positions and the fight.def's round timings are the match's.
	# A team match also has p3, p4, tmode1 and tmode2 (and any match a life, a
	# computer or rounds of its own): each of its partners
	# reads its own replay controller (-pN.input N), where Ikemen GO's default
	# is the pad of the partner's side (main.lua:1074-1080).
	p1="" p2="" stage="" rounds=1
	options=()
	while IFS== read -r key value; do
		case "$key" in
		p1) p1="$value" ;;
		p2) p2="$value" ;;
		p3 | p4) options+=("-$key" "$value" "-$key.input" "${key#p}") ;;
		tmode1 | tmode2) options+=("-$key" "$value") ;;
		life1 | life2) options+=("-p${key#life}.life" "$value") ;;
		lifemax1 | lifemax2) options+=("-p${key#lifemax}.lifeMax" "$value") ;;
		power1 | power2) options+=("-p${key#power}.power" "$value") ;;
		maxpower) options+=("-maxpowermode") ;;
		ai1 | ai2) options+=("-p${key#ai}.ai" "$value") ;;
		rounds) rounds="$value" ;;
		time) options+=("-time" "$value") ;;
		stage) stage="$value" ;;
		esac
	done < <(cd "$repo" && go run ./cmd/ikemen-trace setup -match "$match" -ikemen "$ikemen")
	[ -n "$p1" ] && [ -n "$p2" ] && [ -n "$stage" ] || { echo "$match: ikemen-trace setup gave no p1, p2 and stage" >&2; exit 1; }

	(cd "$repo" && go run ./cmd/ikemen-trace replay -match "$match" -out "$work/match.replay" >/dev/null)

	stdout="$work/$(basename "$match").stdout"
	# A machine that is busy for a moment makes the program skip a frame, and now and
	# then a run has keys nobody pressed (docs/differential.md, No frame skipped): the
	# match is played until one trace has two runs more than all the others together: two
	# runs that agree, or three once one was different. It gives up after seven runs, or
	# fifteen with those that skipped a frame.
	declare -A runs=()
	total=0 confirmed=""
	for try in {1..15}; do
		[ "$total" -lt 7 ] || break
		# Xvfb is started by hand: xvfb-run hung in this image. A build that
		# cannot start (a missing library, an error dialog) would wait forever:
		# the run is capped inside the container, where the timeout reaches it.
		# Its share of the processor is the greatest: a program held up skips a frame.
		docker run --rm --cpu-shares 262144 --user "$(id -u):$(id -g)" -e HOME=/tmp \
			-v "$ikemen:/ikemen" -v "$work/match.replay:/match.replay:ro" \
			-w /ikemen \
			-e OK_REPLAY=/match.replay -e OK_DUMP="$dump" -e OK_DETAIL="$detail" -e LD_PRELOAD=/usr/local/lib/nodraw.so -e LIBGL_ALWAYS_SOFTWARE=1 -e SDL_AUDIODRIVER=dummy -e LD_LIBRARY_PATH=lib \
			-e DISPLAY=:99 \
			"$image" \
			bash -c 'Xvfb :99 -screen 0 1280x720x24 >/dev/null 2>&1 & sleep 1; exec timeout 600 ./Ikemen_GO_Linux "$@"' ikemen \
			-p1 "$p1" -p2 "$p2" ${options[@]+"${options[@]}"} -p2.color 2 -s "$stage" \
			-rounds "$rounds" -debugdump -setvolume 0 -windowed -loadmotif 1 >"$stdout"
		grep -q '^IKEMEN_DUMP:' "$stdout" || { echo "$match: Ikemen GO printed no frame, see $stdout" >&2; exit 1; }
		skipped="$(skipped_frames "$stdout")"
		if [ "$skipped" -ne 0 ]; then
			echo "$match: $skipped frames skipped (try $try)" >&2
			continue
		fi
		# A tick is printed once a frame, twice or once as the machine goes: its state counts once.
		played="$(grep '^IKEMEN_DUMP:' "$stdout" | uniq | sha256sum | cut -d' ' -f1)"
		runs[$played]=$((${runs[$played]:-0} + 1))
		total=$((total + 1))
		if [ $((2 * runs[$played] - total)) -ge 2 ]; then
			confirmed=1
			break
		fi
		[ "$total" -eq 1 ] || echo "$match: the runs of Ikemen GO differ (${#runs[@]} traces in $total runs), played again" >&2
	done
	[ -n "$confirmed" ] || { echo "$match: no trace is that of a clear majority of the runs of Ikemen GO: none to trust" >&2; exit 1; }

	target="$match"
	if [ -n "$outdir" ]; then
		target="$outdir/$(basename "$match")"
		mkdir -p "$target"
	fi
	(cd "$repo" && go run ./cmd/ikemen-trace extract -in "$stdout" -out "$target/$trace" -match "$match")
	{
		printf 'commit %s\n' "$commit"
		[ "$release" = "nightly" ] || printf 'release %s\n' "$release"
		printf 'zip-sha256 %s\n' "$zip_sha"
	} >"$target/ikemen.commit"
	if [ -n "$store" ]; then
		(cd "$repo" && go run ./cmd/ikemen-trace checksums -match "$match" -out "$target")
	fi
	if [ -n "$store" ] && [ -z "$outdir" ]; then
		(cd "$repo" && go run ./cmd/ikemen-trace compare -update-baseline ${gap[@]+"${gap[@]}"} "$match") || gaps=1
	fi
	echo "recorded $target (Ikemen GO $release $commit)"
done
[ -z "$gaps" ]
