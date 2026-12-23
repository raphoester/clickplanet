#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
sh void/build.sh
game="file://$PWD/void/dist/ClickPlanet-Void.html"
for size in "390 844" "1152 740"; do
    set -- $size
    node scripts/mobile.mjs "$game?scenario=contact&pause" \
        --w "$1" --h "$2" --dpr 1 --settle 600 --eval "$(cat void/smoke.js)"
done

# Replay the same visiting players in native Go and the browser build.
# Keep the clock paused while stepping so rendering speed cannot affect it.
native="$(cd ../backend && go run ./internal/void/internal/organism/lab/simulate \
    -runs 1 -seed 3001 -seconds 68 -players 12 -effort 40 -pattern sessions -style mixed)"
expected="$(printf '%s\n' "$native" | awk -F, 'NR == 2 {print $7, $8, $9, $10, $11, $13}')"
actual="$(node scripts/mobile.mjs "$game?scenario=campaign&players=12&effort=40&pattern=sessions&style=mixed&seed=3001&pause" \
    --w 320 --h 568 --dpr 1 --settle 600 --eval '
    (async () => {
        const loaded = () => document.getElementById("start").hidden
        for (let i = 0; !loaded() && i < 140; i++) await new Promise(resolve => setTimeout(resolve, 50))
        if (!loaded()) throw new Error("campaign load failed")
        let frame
        for (let i = 0; i < 68 * 4; i++) frame = globalThis.voidCommand("step")
        const {Players, Hearts, Cells} = JSON.parse(frame)
        return [Players.Clicks, Players.Strikes, Players.Saved, Players.Kills, Hearts.length, Cells.length].join(" ")
    })()')"
if [ "$actual" != "$expected" ]; then
    printf 'Replay differs. Native %s, browser %s\n' "$expected" "$actual" >&2
    exit 1
fi
printf 'Native and WebAssembly replay agree (%s)\n' "$actual"

# A matched bank rush also checks the wave, activity and automatic defence.
native="$(cd ../backend && go run ./internal/void/internal/organism/lab/simulate \
    -scenario outbreak -runs 1 -seed 8101 -seconds 45 -players 25 -effort 40 -pattern rally -style focused)"
expected="$(printf '%s\n' "$native" | awk -F, 'NR == 2 {print $7, $8, $9, $10, $11, $13, $26, $27}')"
actual="$(node scripts/mobile.mjs "$game?scenario=outbreak&players=25&effort=40&pattern=rally&style=focused&seed=8101&pause" \
    --w 390 --h 844 --dpr 1 --settle 600 --eval '
    (async () => {
        const ready = () => document.getElementById("start").hidden
        for (let i = 0; !ready() && i < 140; i++) await new Promise(resolve => setTimeout(resolve, 50))
        if (!ready()) throw new Error("outbreak load failed")
        globalThis.voidCommand("tune", 100, 1, 0, 0)
        let frame, drew = false
        for (let i = 0; i < 45 * 4; i++) {
            frame = globalThis.voidCommand("step")
            if (i % 6 !== 5) continue
            const beat = JSON.parse(frame)
            for (const cell of beat.Cells) {
                if (!cell.Contracting) continue
                const heart = beat.Hearts.find(h => h.ID === cell.ID)
                if (!heart?.Mature || cell.HP !== heart.Energy || cell.Capacity !== heart.Max ||
                    beat.Regulation.Response !== "defend") throw new Error("invalid contraction")
                drew = true
            }
        }
        if (!drew) throw new Error("missing contraction during the rush")
        const {Players, Hearts, Cells, Regulation} = JSON.parse(frame)
        return [Players.Clicks, Players.Strikes, Players.Saved, Players.Kills, Hearts.length, Cells.length,
            Regulation.Defences, Regulation.Brakes].join(" ")
    })()')"
if [ "$actual" != "$expected" ]; then
    printf 'Outbreak differs. Native %s, browser %s\n' "$expected" "$actual" >&2
    exit 1
fi
printf 'Native and WebAssembly outbreak agree (%s)\n' "$actual"

# A group of ten spends two full banks on the crossing. Verify the
# landing and the survivors using the dedicated offline entry point.
native="$(cd ../backend && go run ./internal/void/internal/organism/lab/simulate \
    -scenario channel -runs 1 -seed 8601 -seconds 30 -players 10 -effort 20 -pattern rally -style focused)"
expected="$(printf '%s\n' "$native" | awk -F, 'NR == 1 {for(i=1;i<=NF;i++) col[$i]=i}
    NR == 2 {print $(col["landings_6s"]), $(col["gb_30s"]), $(col["strikes"]), $(col["final"])}')"
actual="$(node scripts/mobile.mjs "file://$PWD/void/dist/ClickPlanet-Void-Manche.html?players=10&effort=20&pattern=rally&style=focused&seed=8601&pause" \
    --w 390 --h 844 --dpr 1 --settle 600 --eval '
    (async () => {
        const ready = () => document.getElementById("start").hidden
        for (let i = 0; !ready() && i < 140; i++) await new Promise(resolve => setTimeout(resolve, 50))
        if (!ready()) throw new Error("channel load failed")
        globalThis.voidCommand("tune", 100, 1, 0, 0)
        let frame, landings
        for (let i = 1; i <= 30 * 4; i++) {
            frame = globalThis.voidCommand("step")
            if (i === 6 * 4) landings = JSON.parse(frame).Filaments.filter(l => l.Remaining === 0).length
        }
        const {Players, Occupied, Cells} = JSON.parse(frame)
        return [landings, Occupied.gb || 0, Players.Strikes, Cells.length].join(" ")
    })()')"
if [ "$actual" != "$expected" ]; then
    printf 'Crossing differs. Native %s, browser %s\n' "$expected" "$actual" >&2
    exit 1
fi
printf 'Native and WebAssembly crossing agree (%s)\n' "$actual"

# Replay the same operator change on both sides of the victory boundary.
# A faster clear opens the victory dialog before the requested stop tick.
for effort in 40 60; do
    native="$(cd ../backend && go run ./internal/void/internal/organism/lab/simulate \
        -scenario outbreak -runs 1 -seed 8101 -seconds 30 -players 25 -effort "$effort" -pattern rally -style focused -retune 6=200)"
    expected="$(printf '%s\n' "$native" | awk -F, 'NR == 2 {print $11, $13, $33, $17}')"
    actual="$(node scripts/mobile.mjs "$game?scenario=outbreak&players=25&effort=$effort&pattern=rally&style=focused&seed=8101&retune=6%3D200&speed=10&until=30" \
        --w 960 --h 720 --dpr 1 --settle 600 --eval '
        (async () => {
            const node = id => document.getElementById(id)
            const done = () => node("settings").open || node("won").open
            for (let i = 0; !done() && i < 240; i++) await new Promise(resolve => setTimeout(resolve, 50))
            if (!done() || !node("scheduled").hidden) throw new Error("scheduled order did not finish")
            const [hearts, tiles] = node("status").textContent.match(/\d+/g)
            return [hearts,tiles,parseInt(node("normal").textContent, 10),node("won").open].join(" ")
        })()')"
    if [ "$actual" != "$expected" ]; then
        printf 'Delayed intervention differs. Native %s, browser %s\n' "$expected" "$actual" >&2
        exit 1
    fi
    printf 'Delayed intervention agrees (%s)\n' "$actual"
done
