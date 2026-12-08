import atlasData from "../../static/countries/atlas.json"
import {countryName} from "../domain/countries.ts"
import {ATLAS_SIZE, ATLAS_URL} from "./viewer/atlasAsset.ts"

type Region = {x: number, y: number, width: number, height: number}

const regions = atlasData as Record<string, Region>

const HEIGHT_PX = 20

// A flag cut from the globe's atlas, so the page loads no other flag image.
export function Flag({code, height = HEIGHT_PX}: {code: string, height?: number}) {
    const region = regions[code]
    if (region === undefined) return null
    const scale = height / region.height
    return (
        <span
            className="flag"
            role="img"
            aria-label={countryName(code)}
            style={{
                width: region.width * scale,
                height,
                backgroundImage: `url(${ATLAS_URL})`,
                backgroundSize: `${ATLAS_SIZE.width * scale}px ${ATLAS_SIZE.height * scale}px`,
                backgroundPosition: `${-region.x * scale}px ${-region.y * scale}px`,
            }}
        />
    )
}
