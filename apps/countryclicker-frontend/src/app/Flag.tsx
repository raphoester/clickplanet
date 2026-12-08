import atlasData from "../../static/countries/atlas.json"
import {countryName} from "../domain/countries.ts"
import {ATLAS_SIZE, ATLAS_URL} from "./viewer/atlasAsset.ts"

type Region = {x: number, y: number, width: number, height: number}

const regions = atlasData as Record<string, Region>

const HEIGHT_PX = 20

// Luckiest Guy's capitals, in em: ClickPlanet's TITLE_CAP_HEIGHT.
const CAP_HEIGHT_EM = 0.716

// A flag cut from the globe's atlas, so the page loads no other flag image.
export function Flag({code, height = HEIGHT_PX, width}: {code: string, height?: number | "cap", width?: number}) {
    const region = regions[code]
    if (region === undefined) return null
    const unit = height === "cap" ? "em" : "px"
    const tall = (height === "cap" ? CAP_HEIGHT_EM : height) / region.height
    const scale = width === undefined ? tall : Math.min(tall, width / region.width)
    return (
        <span
            className="flag"
            role="img"
            aria-label={countryName(code)}
            style={{
                width: `${region.width * scale}${unit}`,
                height: `${region.height * scale}${unit}`,
                backgroundImage: `url(${ATLAS_URL})`,
                backgroundSize: `${ATLAS_SIZE.width * scale}${unit} ${ATLAS_SIZE.height * scale}${unit}`,
                backgroundPosition: `${-region.x * scale}${unit} ${-region.y * scale}${unit}`,
            }}
        />
    )
}
