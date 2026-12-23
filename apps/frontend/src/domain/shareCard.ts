import {Countries, Country, eventFlags} from "./countries.ts";
import {LeaderboardEntry} from "./leaderboard.ts";
import {RECRUITER_PARAM, Source, SOURCES} from "./landing.ts";

const SHARE_ORIGIN = "https://clickplanet.lol"

export const SHARE_FLAG_PARAM = "f"

export type ShareAddress = {
    code: string
    name?: string
}

export type ShareStats = {
    country: Country
    rank: number | null
    tiles: number
}

export function shareStats(leaderboard: readonly LeaderboardEntry[], country: Country, eventArea = 0): ShareStats {
    if (eventFlags.has(country.code)) return {country, rank: null, tiles: eventArea}
    const index = leaderboard.findIndex((entry) => entry.country.code === country.code)
    if (index === -1) return {country, rank: null, tiles: 0}

    return {country, rank: index + 1, tiles: leaderboard[index].tiles}
}

// Every share's address is made here: the name it carries is the player's username, and only once the clips let a
// video show that very name (shown, as GetShownNames answers it); none for a guest.
export function shareAddress(code: string, username: string | undefined, shown: string | undefined): ShareAddress {
    return username && shown === username ? {code, name: username} : {code}
}

// The source first, as every tracked address: /r for a link that is pressed, /v for the one a video shows and a viewer
// types. The flag and the name ride in the query, which nobody has to type short.
export function shareUrl(address: ShareAddress, source: Source = SOURCES.recruitLink): string {
    const query = queryOf(address).map(([key, value]) => `${key}=${encodeURIComponent(value)}`).join("&")
    return `${SHARE_ORIGIN}/${source}${query ? "?" + query : ""}`
}

function queryOf({code, name}: ShareAddress): [string, string][] {
    // A temporary allegiance needs a live event and the player's consent.
    const query: [string, string][] = eventFlags.has(code) ? [] : [[SHARE_FLAG_PARAM, code]]
    // A username holds no "-": each of its spaces is one, since a space would end the link in a message.
    if (name) query.push([RECRUITER_PARAM, name.replaceAll(" ", "-")])
    return query
}

// The flag a link names, as typed. One opened since the build is known only once the page reads the list.
export function sharedFlagCode(url: URL): string | undefined {
    const code = url.searchParams.get(SHARE_FLAG_PARAM)?.trim().toLowerCase()
    return code && !eventFlags.has(code) ? code : undefined
}

export function sharedCountry(url: URL): Country | undefined {
    const code = sharedFlagCode(url)
    return code ? Countries.get(code) : undefined
}

// As a person reads and retypes it: no scheme, and the name in its own letters.
export function shareLabel(address: ShareAddress, source: Source = SOURCES.recruitLink): string {
    const query = queryOf(address).map(([key, value]) => `${key}=${value}`).join("&")
    return `${SHARE_ORIGIN.replace(/^https?:\/\//, "")}/${source}${query ? "?" + query : ""}`
}

export type LinkPlacement = {beside: boolean, scale: number}

export function linkPlacement(link: number, beside: number, line: number): LinkPlacement {
    if (link <= beside) return {beside: true, scale: 1}
    return {beside: false, scale: Math.min(1, line / link)}
}

export function withoutSharedFlag(url: URL): URL {
    const stripped = new URL(url)
    stripped.searchParams.delete(SHARE_FLAG_PARAM)
    return stripped
}

export function shareFileName(code: string): string {
    return `clickplanet-${code}.png`
}

const MIN_ASPECT = 9 / 16
const MAX_ASPECT = 16 / 9

const MIN_EDGE = 720

const MAX_EDGE = 2400

const MAX_SCALE = 2

export type Crop = {x: number, y: number, width: number, height: number}

export type CardLayout = {
    crop: Crop
    width: number
    height: number
}

export function cardLayout(width: number, height: number): CardLayout {
    const crop = cropToAspect(width, height)
    return {crop, ...cardSize(crop.width, crop.height)}
}

export function cropToAspect(width: number, height: number): Crop {
    if (width <= 0 || height <= 0) return {x: 0, y: 0, width, height}

    const aspect = width / height

    if (aspect < MIN_ASPECT) {
        const kept = Math.round(width / MIN_ASPECT)
        return {x: 0, y: Math.round((height - kept) / 2), width, height: kept}
    }

    if (aspect > MAX_ASPECT) {
        const kept = Math.round(height * MAX_ASPECT)
        return {x: Math.round((width - kept) / 2), y: 0, width: kept, height}
    }

    return {x: 0, y: 0, width, height}
}

export function cardSize(width: number, height: number): {width: number, height: number} {
    const scale = cardScale(width, height)
    return {width: Math.round(width * scale), height: Math.round(height * scale)}
}

export function cardScale(width: number, height: number): number {
    if (width <= 0 || height <= 0) return 1

    return Math.min(
        Math.max(1, MIN_EDGE / Math.min(width, height)),
        MAX_SCALE,
        MAX_EDGE / Math.max(width, height),
    )
}

export function fitInBox(
    source: {width: number, height: number},
    box: {width: number, height: number},
): {width: number, height: number} {
    if (source.width <= 0 || source.height <= 0) return {width: 0, height: 0}

    const scale = Math.min(box.width / source.width, box.height / source.height)
    return {width: source.width * scale, height: source.height * scale}
}
