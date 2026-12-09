import {CSSProperties} from "react";
import atlasRegions from "@flag-atlas/atlas.json";
import {ATLAS_SIZE, ATLAS_URL} from "@flag-atlas/atlasAsset.ts";
import {TITLE_CAP_HEIGHT} from "./titleFont.ts";
import "./CountryFlag.css"

type Shape = {width: number, height: number}
type Region = Shape & {x: number, y: number}

// A flag that has its own picture, outside the atlas: a flag a game sells.
export type FlagImage = Shape & {url: string}

const BOX = {width: 1, height: TITLE_CAP_HEIGHT} as const
const BOX_STYLE: CSSProperties = {width: `${BOX.width}em`, height: `${BOX.height}em`}
const BLANK_STYLE = frameOf({width: 3, height: 2})

const regions = new Map<string, Region>(Object.entries(atlasRegions))
const sprites = new Map<string, CSSProperties>()

export type CountryFlagProps = {
    code: string,
    picture?: FlagImage,
}

// A flag beside text: a box as wide as 1em and as tall as the display face's capitals, which sits on the text's
// baseline. The flag is its sprite in the app's atlas, or the picture handed in; with neither, a plain grey flag.
export default function CountryFlag(props: CountryFlagProps) {
    if (props.code === "") return null
    const pictured = props.picture !== undefined || regions.has(props.code)

    return <span className="country-flag" aria-hidden="true" style={BOX_STYLE}>
        <span className={pictured ? "country-flag-sprite" : "country-flag-sprite country-flag-blank"}
              style={props.picture ? pictureStyle(props.picture) : spriteStyle(props.code)}/>
    </span>
}

function pictureStyle(picture: FlagImage): CSSProperties {
    return {
        ...frameOf(picture),
        backgroundImage: `url("${encodeURI(picture.url)}")`,
        backgroundSize: "100% 100%",
    }
}

function spriteStyle(code: string): CSSProperties {
    const known = sprites.get(code)
    if (known) return known

    const region = regions.get(code)
    if (!region) return BLANK_STYLE
    const style = {...frameOf(region), ...cutOf(region)}
    sprites.set(code, style)
    return style
}

function frameOf(shape: Shape): CSSProperties {
    const scale = scaleOf(shape)
    const height = shape.height * scale
    return {width: `${shape.width * scale}em`, height: `${height}em`, marginTop: `${(BOX.height - height) / 2}em`}
}

function cutOf(region: Region): CSSProperties {
    const scale = scaleOf(region)
    return {
        backgroundImage: `url("${ATLAS_URL}")`,
        backgroundSize: `${ATLAS_SIZE.width * scale}em ${ATLAS_SIZE.height * scale}em`,
        backgroundPosition: `${-region.x * scale}em ${-region.y * scale}em`,
    }
}

function scaleOf(shape: Shape): number {
    return Math.min(BOX.width / shape.width, BOX.height / shape.height)
}
