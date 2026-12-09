import type {Colour} from "@clickplanet/globe/domain/flagColors.ts"
import {pictureColours} from "@clickplanet/globe/flagPictureColours.ts"
import {flagCatalog} from "./flagsStore.ts"

// A flag as one image file: a sold flag's own picture, a built one's SVG.
export function flagPictureUrl(code: string): string {
    return flagCatalog().pictureOf(code)?.url ?? `/static/countries/svg/${code}.svg`
}

// The colours of a flag's picture, the most first, none when it cannot be read.
export function flagPictureColours(code: string): Promise<Colour[]> {
    return pictureColours(flagPictureUrl(code))
}
