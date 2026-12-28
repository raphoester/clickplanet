import {degreesOf, type Place, pinProblems} from "../flags/pin.ts"

export type Site = {mode: "auto"} | {mode: "tile", tile: string} | {mode: "gps", latitude: string, longitude: string}
type Resolved = {tile: number, coordinates?: Place}
export const siteNames = ["Origin", "Spore landing", "Front 3", "Front 4", "Front 5"]
export const automatic: Site[] = siteNames.map(() => ({mode: "auto"}))
export const colonySize = 400

export function readSites(sites: Site[]): Resolved[] | undefined {
    const resolved = sites.map(readSite)
    if (resolved.every((s): s is Resolved => s !== undefined)) return resolved
}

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
