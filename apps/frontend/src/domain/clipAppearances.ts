import {Appearance, ClipLink, Platform} from "../backends/clips.ts"
import {TIKTOK_PROFILE, YOUTUBE_CHANNEL} from "../links.ts"

export const APPEARANCES_READ_GAP_MS = 10 * 60_000

export function readDue(lastReadAt: number | undefined, now: number): boolean {
    return lastReadAt === undefined || now - lastReadAt >= APPEARANCES_READ_GAP_MS
}

export type WatchLink = {
    platform: Platform
    url: string
}

export function watchLinksOf(appearance: Appearance): WatchLink[] {
    const platforms = new Set<Platform>()
    return appearance.links.flatMap((link) => {
        if (platforms.has(link.platform)) return []
        platforms.add(link.platform)
        return [watchLinkOf(link)]
    })
}

function watchLinkOf({platform, url}: ClipLink): WatchLink {
    switch (platform) {
        case "tiktok":
            return {platform, url: url || TIKTOK_PROFILE}
        case "youtube":
            return {platform, url: url || YOUTUBE_CHANNEL}
    }
}

export function appearanceToShow(appearances: readonly Appearance[], shown: ReadonlySet<string>): Appearance | undefined {
    return appearances
        .filter((appearance) => !shown.has(appearance.postId) && watchLinksOf(appearance).length > 0)
        .reduce<Appearance | undefined>(
            (newest, appearance) => !newest || appearance.scheduledAt > newest.scheduledAt ? appearance : newest, undefined)
}

// Once one clip was shown, the older ones of the same read are no news either: each is marked shown.
export function shownWith(seen: readonly Appearance[]): string[] {
    return [...new Set(seen.map((appearance) => appearance.postId))]
}

export function parseShownClips(raw: string | null): string[] {
    if (raw === null) return []

    let stored: unknown
    try {
        stored = JSON.parse(raw)
    } catch {
        return []
    }
    if (!Array.isArray(stored)) return []

    return stored.filter((id): id is string => typeof id === "string")
}
