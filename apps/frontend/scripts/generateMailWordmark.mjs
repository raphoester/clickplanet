// The wordmark every mail of the game wears: "ClickPlanet" in Luckiest Guy, gold with the ink outline the page draws its
// big lines with (--text-outline), as a PNG, since Gmail draws no web font. The backend's letterhead links it
// (internal/shared/cpletterhead), by the URL this prints: a mail sent keeps its link for good, so a wordmark once
// written is never removed (docs/static-assets.md).
import crypto from "node:crypto"
import fs from "node:fs"
import path from "node:path"
import sharp from "sharp"

// Google Fonts' file of Luckiest Guy (Apache 2.0), by its version, and the bytes it was drawn with.
const FONT = "https://fonts.gstatic.com/s/luckiestguy/v25/_gP_1RrxsjcxVyin9l9n_j2RSg.ttf"
const FONT_SHA256 = "bde64ad70289579762149264eeaad6f2bf19b542eca5d62ca9fb0d9cb04a47b2"
const CACHE = "node_modules/.cache/mail"
const OUT = "static/mail"
const WORD = "ClickPlanet"

// Twice the size a mail shows it at, for a sharp picture on a phone.
const SCALE = 2
// The page's --display-xl; the outline's offsets are --text-outline's.
const FONT_PX = 30
const OUTLINE = [[2, 2], [-2, 2], [2, -2], [-2, -2], [0, 4]]

async function font() {
    const cached = path.join(CACHE, "LuckiestGuy-v25.ttf")
    if (!fs.existsSync(cached)) {
        const response = await fetch(FONT)
        if (!response.ok) throw new Error(`${FONT}: HTTP ${response.status}`)
        fs.mkdirSync(CACHE, {recursive: true})
        fs.writeFileSync(cached, Buffer.from(await response.arrayBuffer()))
    }
    const sum = crypto.createHash("sha256").update(fs.readFileSync(cached)).digest("hex")
    if (sum !== FONT_SHA256) throw new Error(`${cached} is not the font the wordmark was drawn with: sha256 ${sum}`)
    return cached
}

function token(name) {
    const tokens = fs.readFileSync("node_modules/@clickplanet/ui/src/tokens.css", "utf8")
    const found = tokens.match(new RegExp(`--${name}:\\s*(#[0-9A-Fa-f]{6});`))
    if (!found) throw new Error(`no --${name} in @clickplanet/ui/tokens.css`)
    return found[1]
}

async function word(fontfile, color) {
    const {data, info} = await sharp({
        text: {
            text: `<span foreground="${color}">${WORD}</span>`,
            font: "Luckiest Guy",
            fontfile,
            rgba: true,
            // Pango sizes text in points: at 72 dpi a point is a pixel.
            dpi: 72 * SCALE * FONT_PX / 12,
        },
    }).png().toBuffer({resolveWithObject: true})
    return {data, width: info.width, height: info.height}
}

const fontfile = await font()
const ink = await word(fontfile, token("ink"))
const gold = await word(fontfile, token("gold"))

const pad = 4 * SCALE
const canvas = sharp({
    create: {width: gold.width + 2 * pad, height: gold.height + 2 * pad, channels: 4, background: {r: 0, g: 0, b: 0, alpha: 0}},
}).composite([
    ...OUTLINE.map(([x, y]) => ({input: ink.data, left: pad + x * SCALE, top: pad + y * SCALE})),
    {input: gold.data, left: pad, top: pad},
])
const bytes = await sharp(await canvas.png().toBuffer()).trim({background: {r: 0, g: 0, b: 0, alpha: 0}})
    .png({compressionLevel: 9, palette: true})
    .toBuffer({resolveWithObject: true})

const hash = crypto.createHash("sha256").update(bytes.data).digest("hex").slice(0, 8)
const file = `wordmark-${hash}.png`
fs.mkdirSync(OUT, {recursive: true})
fs.writeFileSync(path.join(OUT, file), bytes.data)

const width = Math.round(bytes.info.width / SCALE)
const height = Math.round(bytes.info.height / SCALE)
console.log(`${file}  ${bytes.info.width}x${bytes.info.height} px, ${Math.round(bytes.data.length / 1024)} KB`)
console.log(`the backend's letterhead (internal/shared/cpletterhead/wordmark.go):`)
console.log(`    url https://clickplanet.lol/static/mail/${file}`)
console.log(`    shown at ${width}x${height}`)
