import {degreesOf, type Place, pinProblems} from "../flags/pin.ts"

export type Site = {mode: "auto"} | {mode: "tile", tile: string} | {mode: "gps", latitude: string, longitude: string}
export type Front = "origin" | "spore"
type Resolved = {tile: number, coordinates?: Place}
export type Placement = {fronts: number, origin: Site, spore: Site}
export const automatic: Placement = {fronts: 2, origin: {mode: "auto"}, spore: {mode: "auto"}}

export function located({latitude, longitude}: Place): Site {
    return {mode: "gps", latitude: String(latitude), longitude: String(longitude)}
}

// A missing or malformed value in a manual field must never fall back to automatic placement.
export function readSite(site: Site): Resolved | undefined {
    if (site.mode === "auto") return {tile: 0}
    if (site.mode === "tile") {
        const tile = Number(site.tile)
        return /^[1-9][0-9]*$/.test(site.tile) && tile <= 0xffffffff ? {tile} : undefined
    }
    const latitude = degreesOf(site.latitude), longitude = degreesOf(site.longitude)
    if (latitude === undefined || longitude === undefined || pinProblems({latitude, longitude}).length > 0) return
    return {tile: 0, coordinates: {latitude, longitude}}
}
