import {CapturedFrame} from "@clickplanet/globe/capture.ts";
import {BLANK_REGION, Region, regions} from "@clickplanet/globe/atlas.ts";
import {ATLAS_URL} from "../viewer/atlasAsset.ts";
import {flagCatalog} from "../flags/flagsStore.ts";
import {VOID_FLAG} from "../../domain/countries.ts";
import voidMark from "../components/void-flag.svg";
import {
    cardLayout,
    Crop,
    fitInBox,
    linkPlacement,
    ShareAddress,
    shareLabel,
    ShareStats,
} from "../../domain/shareCard.ts";
import {translator} from "../../i18n/page.ts";
import {TITLE_CAP_HEIGHT} from "@clickplanet/ui/titleFont.ts";
import {statsLine} from "./shareLines.ts";

const LOGO_URL = "/static/logo-planet.svg"

const WORDMARK = "ClickPlanet"

type Look = {
    display: string
    text: string
    ink: string
    panel: string
    white: string
    soft: string
    faint: string
}

export async function drawShareCard(frame: CapturedFrame, stats: ShareStats, address: ShareAddress): Promise<Blob> {
    const {crop, ...size} = cardLayout(frame.width, frame.height)

    const canvas = document.createElement("canvas")
    canvas.width = size.width
    canvas.height = size.height

    const context = canvas.getContext("2d")
    if (!context) throw new Error("this browser would not give a 2D context for the share image")

    drawGlobe(context, frame, crop, size)

    const look = lookOfThePage()

    // Fonts must be ready before the first measureText: a fallback face measures differently.
    const picture = stats.country.code === VOID_FLAG ? {url: voidMark} : flagCatalog().pictureOf(stats.country.code)
    const [atlas, logo, sold] = await Promise.all([
        loadImage(ATLAS_URL),
        loadImage(LOGO_URL),
        picture && loadImage(picture.url, "anonymous").catch((e: unknown) => {
            console.warn("the flag's picture did not load for the share image: it is drawn grey", e)
            return undefined
        }),
        fontsReady(look, translator().country(stats.country.code) + statsLine(stats)),
    ])

    drawMasthead(context, size, address, logo, look)
    const built = regions.get(stats.country.code)
    drawBadge(context, size, stats, look, sold
        ? {image: sold, region: {x: 0, y: 0, width: sold.naturalWidth, height: sold.naturalHeight}}
        : built && {image: atlas, region: built})

    return encode(canvas)
}

function lookOfThePage(): Look {
    const style = getComputedStyle(document.documentElement)
    const token = (name: string) => style.getPropertyValue(name).trim()

    return {
        display: token("--font-display"),
        text: token("--font-text"),
        ink: token("--ink"),
        panel: token("--panel"),
        white: token("--text"),
        soft: token("--text-soft"),
        faint: token("--text-faint"),
    }
}

function drawGlobe(
    context: CanvasRenderingContext2D,
    frame: CapturedFrame,
    crop: Crop,
    size: {width: number, height: number},
) {
    const source = document.createElement("canvas")
    source.width = frame.width
    source.height = frame.height
    source.getContext("2d")?.putImageData(
        new ImageData(frame.pixels, frame.width, frame.height), 0, 0)

    context.imageSmoothingEnabled = true
    context.imageSmoothingQuality = "high"
    context.drawImage(source,
        crop.x, crop.y, crop.width, crop.height,
        0, 0, size.width, size.height)
}

function drawMasthead(
    context: CanvasRenderingContext2D,
    size: {width: number, height: number},
    address: ShareAddress,
    logo: HTMLImageElement,
    look: Look,
) {
    const unit = Math.min(size.width, size.height) / 100
    const margin = 4 * unit
    const logoSize = 9 * unit
    const middle = margin + logoSize / 2

    context.drawImage(logo, margin, margin, logoSize, logoSize)

    context.textBaseline = "alphabetic"

    const nameSize = 5 * unit
    const nameLeft = margin + logoSize + 1.6 * unit
    context.textAlign = "left"
    context.font = `${nameSize}px ${look.display}`
    const nameRight = nameLeft + context.measureText(WORDMARK).width
    outlinedText(context, WORDMARK, nameLeft, capCentred(context, middle, nameSize), 0.7 * unit, look)

    const link = shareLabel(address)
    const linkSize = 3.2 * unit
    context.font = `600 ${linkSize}px ${look.text}`
    const placement = linkPlacement(context.measureText(link).width,
        size.width - margin - nameRight - 3 * unit, size.width - margin * 2)
    if (placement.beside) {
        context.textAlign = "right"
        outlinedText(context, link, size.width - margin, capCentred(context, middle, linkSize), 0.5 * unit, look)
        return
    }

    const fitted = linkSize * placement.scale
    context.textAlign = "left"
    context.font = `600 ${fitted}px ${look.text}`
    outlinedText(context, link, margin, margin + logoSize + 3 * unit + capHeight(context, fitted), 0.5 * unit, look)
}

function drawBadge(
    context: CanvasRenderingContext2D,
    size: {width: number, height: number},
    stats: ShareStats,
    look: Look,
    // A built flag's sprite out of the atlas, or a sold one's own picture; none, a flag with neither, is drawn grey.
    picture: {image: HTMLImageElement, region: Region} | undefined,
) {
    const unit = Math.min(size.width, size.height) / 100
    const margin = 4 * unit
    const padding = 3.2 * unit
    const gap = 2.2 * unit
    let nameSize = 7 * unit
    const labelSize = 3 * unit

    const region = picture?.region
    const name = translator().country(stats.country.code)
    const flag = fitInBox(region ?? BLANK_REGION, {width: 9 * unit, height: 6 * unit})

    context.textAlign = "left"

    const flagRun = flag.width > 0 ? flag.width + gap : 0
    const room = size.width - margin * 2 - padding * 2 - flagRun
    context.font = `${nameSize}px ${look.display}`
    const natural = context.measureText(name).width
    if (natural > room) {
        nameSize *= room / natural
        context.font = `${nameSize}px ${look.display}`
    }
    const nameWidth = context.measureText(name).width
    const nameCap = capHeight(context, nameSize)

    const label = statsLine(stats)
    context.font = `600 ${labelSize}px ${look.text}`
    const labelWidth = context.measureText(label).width
    const labelCap = capHeight(context, labelSize)

    const topRow = Math.max(flag.height, nameCap)
    const width = Math.max(flagRun + nameWidth, labelWidth) + padding * 2
    const height = topRow + gap + labelCap + padding * 2
    const left = margin
    const top = size.height - margin - height

    panel(context, left, top, width, height, 2.6 * unit, unit, look)

    const middle = top + padding + topRow / 2
    if (picture && region) {
        context.drawImage(picture.image,
            region.x, region.y, region.width, region.height,
            left + padding, middle - flag.height / 2, flag.width, flag.height)
    } else {
        context.fillStyle = look.faint
        context.fillRect(left + padding, middle - flag.height / 2, flag.width, flag.height)
    }

    drop(context, 0.5 * unit, look)
    context.fillStyle = look.white
    context.textBaseline = "alphabetic"
    context.font = `${nameSize}px ${look.display}`
    context.fillText(name,
        left + padding + flagRun, capCentred(context, middle, nameSize))

    clearShadow(context)
    context.fillStyle = look.soft
    context.font = `600 ${labelSize}px ${look.text}`
    context.fillText(label, left + padding, top + padding + topRow + gap + labelCap)
}

function capCentred(context: CanvasRenderingContext2D, middle: number, fontSize: number): number {
    return middle + capHeight(context, fontSize) / 2
}

function capHeight(context: CanvasRenderingContext2D, fontSize: number): number {
    const measured = context.measureText("H").actualBoundingBoxAscent

    return measured > 0 ? measured : fontSize * TITLE_CAP_HEIGHT
}

function outlinedText(
    context: CanvasRenderingContext2D,
    text: string,
    x: number, y: number,
    outline: number,
    look: Look,
) {
    context.lineJoin = "round"
    context.lineWidth = outline
    context.strokeStyle = look.ink
    drop(context, outline, look)
    context.strokeText(text, x, y)
    clearShadow(context)

    context.fillStyle = look.white
    context.fillText(text, x, y)
}

function panel(
    context: CanvasRenderingContext2D,
    x: number, y: number, width: number, height: number,
    radius: number,
    unit: number,
    look: Look,
) {
    const outline = 0.45 * unit

    roundedRect(context, x, y + 0.7 * unit, width, height, radius)
    context.fillStyle = look.ink
    context.fill()

    roundedRect(context, x, y, width, height, radius)
    context.fillStyle = look.panel
    context.fill()
    context.lineWidth = outline
    context.strokeStyle = look.ink
    context.stroke()
}

function roundedRect(
    context: CanvasRenderingContext2D,
    x: number, y: number, width: number, height: number,
    radius: number,
) {
    context.beginPath()
    if (context.roundRect) context.roundRect(x, y, width, height, radius)
    else context.rect(x, y, width, height)
}

function drop(context: CanvasRenderingContext2D, offset: number, look: Look) {
    context.shadowColor = look.ink
    context.shadowOffsetX = 0
    context.shadowOffsetY = offset
    context.shadowBlur = 0
}

function clearShadow(context: CanvasRenderingContext2D) {
    context.shadowColor = "transparent"
    context.shadowOffsetX = 0
    context.shadowOffsetY = 0
    context.shadowBlur = 0
}

const images = new Map<string, Promise<HTMLImageElement>>()

// A picture of another origin is asked for with CORS, or the canvas could not be read back into a file.
function loadImage(url: string, crossOrigin?: "anonymous"): Promise<HTMLImageElement> {
    const known = images.get(url)
    if (known) return known

    const loading = new Promise<HTMLImageElement>((resolve, reject) => {
        const image = new Image()
        if (crossOrigin) image.crossOrigin = crossOrigin
        image.onload = () => resolve(image)
        image.onerror = () => {
            images.delete(url)
            reject(new Error(`${url} could not be loaded for the share image`))
        }
        image.src = url
    })

    images.set(url, loading)
    return loading
}

// A face's Latin Extended letters ("Ł", "ř") are a subset of their own, loaded only for a text that has them.
async function fontsReady(look: Look, text: string): Promise<void> {
    await Promise.all([`16px ${look.display}`, `600 16px ${look.text}`]
        .map((font) => document.fonts?.load(font, text)))
    await document.fonts?.ready
}

function encode(canvas: HTMLCanvasElement): Promise<Blob> {
    return new Promise((resolve, reject) => {
        canvas.toBlob(
            (blob) => blob ? resolve(blob) : reject(new Error("the share image could not be encoded")),
            "image/png")
    })
}
