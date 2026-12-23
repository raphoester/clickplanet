#!/bin/sh
# Regenerate matched trials against the same rules as the two playable builds.
set -eu
cd "$(dirname "$0")/.."
out="$PWD/void/dist"
mkdir -p "$out"
scratch="$(mktemp -d "$out/.study-XXXXXX")"
trap 'rm -rf "$scratch"' EXIT
trap 'exit 1' INT TERM HUP
csv="$out/ClickPlanet-Void-Eruption.csv"
report="$out/ClickPlanet-Void-Eruption.html"

build_report() {
    # Only the simulator's numeric and enum fields may enter the HTML.
    # Refuse an incomplete study, a changed format or a failed safety bound.
    awk -F, '
        /[^a-zA-Z0-9_,.-]/ { exit 1 }
        NR == 1 { for (i=1; i<=NF; i++) col[$i]=i; fields=NF; next }
        NF != fields || $1 != "outbreak" || $(col["initial"]) != 800 ||
            $(col["initial_hearts"]) != 12 || $(col["peak"]) < $(col["final"]) ||
            $(col["max_rise_30s"]) > 60 || $(col["strikes"]) > $(col["clicks"]) { exit 1 }
        END { if (NR != 5101) exit 1 }
    ' "$1"
    node_modules/.bin/esbuild void/study.ts --bundle --target=es2022 --minify --outfile="$scratch/report.js"
    sed -e "/<!-- trials -->/r $1" -e '/<!-- trials -->/d' \
        -e "/\/\\* report \\*\//r $scratch/report.js" void/study.html > "$scratch/report.html"
    mv "$scratch/report.html" "$report"
    echo "$report"
}
if [ "${1:-}" = --report-only ]; then
    build_report "$csv"
    exit
fi

(cd ../backend && go build -trimpath -o "$scratch/simulate" ./internal/void/internal/organism/lab/simulate)
if [ "${1:-}" = --channel ]; then
    "$scratch/simulate" -scenario channel -seconds 120 -players 10 -effort 0,10,20,30,40,50 \
        -pattern rally -style focused,mixed -seed 8601 -runs 100 > "$scratch/sea.csv"
    awk -F, '
        /[^a-zA-Z0-9_,.-]/ { exit 1 }
        NR == 1 { for (i=1; i<=NF; i++) col[$i]=i; fields=NF; next }
        NF != fields || $1 != "channel" || $2 != (NR <= 601 ? "focused" : "mixed") ||
            $3 != 10 || $4 != int((NR-2)%600/100)*10 || $5 != 8601+(NR-2)%100 || $6 != 120 ||
            $(col["landings_6s"]) > 24 || $(col["max_rise_30s"]) > 60 ||
            $(col["strikes"]) > $(col["clicks"]) { exit 1 }
        END {
            if (NR != 1201 || !col["gb_6s"] || !col["gb_30s"] || !col["gb_final"] ||
                !col["landings_6s"] || !col["first_gap_s"]) exit 1
        }
    ' "$scratch/sea.csv"
    node_modules/.bin/esbuild void/channel-study.ts --bundle --target=es2022 --minify --outfile="$scratch/report.js"
    sed -e "/<!-- trials -->/r $scratch/sea.csv" -e '/<!-- trials -->/d' \
        -e "/\/\\* report \\*\//r $scratch/report.js" void/channel-study.html > "$scratch/sea.html"
    mv "$scratch/sea.csv" "$out/ClickPlanet-Void-Manche.csv"
    mv "$scratch/sea.html" "$out/ClickPlanet-Void-Manche-Essais.html"
    echo "$out/ClickPlanet-Void-Manche-Essais.html"
    exit
fi
run_trials() {
    "$scratch/simulate" -scenario outbreak "$@" > "$scratch/part.csv"
    if [ ! -e "$scratch/all.csv" ]; then
        head -n 1 "$scratch/part.csv" > "$scratch/all.csv"
    fi
    tail -n +2 "$scratch/part.csv" >> "$scratch/all.csv"
}
rush() {
    run_trials -seed 8101 -seconds 135 -players 25 -pattern rally -runs 100 "$@"
}
for automatic in true false; do
    echo "Opening rushes, automatic corrections $automatic"
    rush -auto="$automatic" -effort 0,20,40,60,100 -style focused,mixed
done
for delay in 3 6 9 12 15; do
    echo "Operator changes power after $delay seconds of combat"
    rush -effort 60,100 -style focused -retune "$delay=200"
done
for power in 50 125 150 175 200; do
    echo "Base power $power%"
    rush -effort 40,60,100 -style focused -strength "$power"
done
echo "Thirty-minute runs"
run_trials -seed 8301 -seconds 1815 -players 12 -effort 20,40,60 -pattern steady,sessions -style mixed -runs 50
echo "Small and large groups"
run_trials -seed 8401 -seconds 615 -players 5,25 -effort 20,40,60 -pattern steady,sessions -style mixed -runs 25
build_report "$scratch/all.csv"
mv "$scratch/all.csv" "$csv"
echo "$csv"
