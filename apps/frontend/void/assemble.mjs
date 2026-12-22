// Only this opt-in experiment assembles a browser copy of Planet's Go rules.
// Both normal app builds remain independent.
import {readFileSync, writeFileSync} from "node:fs"
import {join} from "node:path"
import {gzipSync} from "node:zlib"
import {LinearSRGBColorSpace} from "three"

import {terrainColours} from "@clickplanet/globe/terrain.ts"
import {readBoard, readBorders, readTerrain} from "../scripts/map/board.mjs"

const scratch = process.argv.at(-1)
const text = file => readFileSync(file, "utf8")
const pack = bytes => gzipSync(bytes, {level: 7}).toString("base64")
const dataURL = (type, file) => "data:" + type + ";base64," + readFileSync(file).toString("base64")

const area = JSON.parse(text(join(scratch, "area.json")))
const board = readBoard(join("static/boards", area.Board))
const {codes, landmass} = readBorders(board)
const {terrain} = readTerrain(board)
const palette = terrainColours().map(color => "#" + color.getHexString(LinearSRGBColorSpace))
const flags = {}
for (const tile of area.Tiles) {
    const index = tile.ID - 1
    if (tile.Flag !== codes[landmass[index]]) throw new Error("frontend and backend board differ at tile " + tile.ID)
    tile.Color = palette[terrain[board.ids[index]]]
    if (tile.Flag && !flags[tile.Flag])
        flags[tile.Flag] = dataURL("image/png", "static/countries/png100px/" + tile.Flag + ".png")
}
const ui = "node_modules/@clickplanet/ui/src/"
const font = dataURL("font/woff2", ui + "fonts/turkish-display.woff2")
const tokens =
    text(ui + "tokens.css").replaceAll("./fonts/turkish-display.woff2", font) +
    text("src/tokens.css").replace('@import "@clickplanet/ui/tokens.css";', "")
const slots = {
    tokens,
    style: text("void/style.css") + "\n" + text("void/live.css"),
    runtime: text(join(scratch, "wasm_exec.js")),
    application: text(join(scratch, "main.js")),
    connection: "",
    flags: JSON.stringify(flags),
    area: pack(JSON.stringify(area)),
    engine: pack(readFileSync(join(scratch, "engine.wasm"))),
}
const template = text("void/index.html")
const fill = (source, values) =>
    source.replace(/\{\{(\w+)\}\}/g, (_, key) => {
        if (!Object.hasOwn(values, key)) throw new Error("unknown asset " + key)
        return values[key]
    })
const html = fill(template, slots)
writeFileSync(join(scratch, "ClickPlanet-Void.html"), html)
writeFileSync(
    join(scratch, "ClickPlanet-Void-Manche.html"),
    html.replace('<html lang="fr">', '<html lang="fr" data-scenario="channel">')
        .replace("ClickPlanet · Le Void</title>", "ClickPlanet · La traversée de la Manche</title>")
)
const connection = JSON.stringify({
    api: process.env.VITE_API_BASE_URL || "",
    sitekey: process.env.VITE_TURNSTILE_SITEKEY || "",
}).replaceAll("<", "\\u003c")
const practice = fill(template.replace(/<!-- solo -->[\s\S]*?<!-- \/solo -->/g, ""), {
    ...slots,
    application: text(join(scratch, "join.js")),
    connection: '<script type="application/json" id="connection">' + connection + "</script>",
})
writeFileSync(join(scratch, "ClickPlanet-Void-Repetition.html"), practice)
console.log(
    "ClickPlanet • " + area.Board + " • " + area.Tiles.length + " tiles • " + (html.length / 1e6).toFixed(1) + " MB"
)
