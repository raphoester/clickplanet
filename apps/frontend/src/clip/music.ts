import {ANTHEMS} from "../app/anthem/anthemsAsset.ts"
import {startOf} from "../domain/clip/music.ts"
import {continents, flagOfContinent} from "../domain/regions.ts"
import {HIGHLIGHTS} from "./anthemHighlightsAsset.ts"
import {CLIP_ANTHEMS} from "./clipAnthemsAsset.ts"
import {nameOf} from "./names.ts"

export const RECORDED = {...ANTHEMS, ...CLIP_ANTHEMS}

export type ClipMusic = {url: string, title: string, whose: string, code: string, from: number, credit?: string}

export function musicOf(code: string | undefined, seconds: number): ClipMusic | undefined {
    if (code === undefined || !(code in RECORDED)) return undefined
    const {url, title, credit} = RECORDED[code]
    const whose = continents().find((continent) => flagOfContinent(continent) === code) ?? nameOf(code)
    return {
        url, title, whose, code, from: startOf(HIGHLIGHTS[url], seconds),
        credit: typeof credit === "object"
            ? `${title} by ${credit.artist} — ${credit.source} — ${credit.license} ${credit.licenseUrl} (excerpt)`
            : credit,
    }
}
