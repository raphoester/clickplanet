#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
out="$PWD/void/dist"
mkdir -p "$out"
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
trap 'exit 1' INT TERM HUP
node_modules/.bin/tsc --project void/tsconfig.json
node_modules/.bin/esbuild void/main.ts --bundle --target=es2022 --minify --outfile="$scratch/main.js"
node_modules/.bin/esbuild void/join.ts --bundle --target=es2022 --minify --outfile="$scratch/join.js"
cd ../backend
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$scratch/engine.wasm" ./internal/void/internal/organism/lab/simulate
go run ./internal/void/internal/organism/lab/export > "$scratch/area.json"
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$scratch/"
cd ../frontend
node_modules/.bin/vite-node void/assemble.mjs -- "$scratch"
mv "$scratch/ClickPlanet-Void.html" "$out/"
mv "$scratch/ClickPlanet-Void-Manche.html" "$out/"
mv "$scratch/ClickPlanet-Void-Repetition.html" "$out/"
printf '%s\n' "$out/ClickPlanet-Void.html"
