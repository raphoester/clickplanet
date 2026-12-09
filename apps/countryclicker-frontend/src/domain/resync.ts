import type {Match} from "./match.ts"

// How long the page's clock may sit at 0:00 with no end told before the page reads the match again.
export const OVERDUE_MS = 2000

// How often it reads it again while the end still does not come: the page's clock may run ahead of the server's.
export const OVERDUE_AGAIN_MS = 15_000

// Whether the match should have ended by the page's clock, and the page was told no end: its stream missed it.
export function overdue(match: Match, now: number): boolean {
    return match.phase === "playing" && match.endsAt !== undefined && now - match.endsAt.getTime() >= OVERDUE_MS
}

export type Whereabouts = {kind: "match", id: string} | {kind: "home"}

// Where the page goes once its room is gone: the room the server says the guest is in now, else home.
export function afterGone(gone: string, current: string | undefined): Whereabouts {
    return current === undefined || current === gone ? {kind: "home"} : {kind: "match", id: current}
}
