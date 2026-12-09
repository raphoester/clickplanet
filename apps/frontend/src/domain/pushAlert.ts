// An attack alert, as the alerts module sends it to a browser: the facts alone, in a small JSON payload
// (docs/web-push.md). The service worker writes the words in the player's language.
export type AttackAlert = {
    send: string
    victim: string
    attacker: string
    tiles: number
    // Empty when the server names no ground.
    ground: string
    view?: {lat: number, lon: number, zoom: number}
}

const PUSH_PARAM = "push"

// undefined: a kind this page does not know, or a payload that is not an attack's.
export function attackAlertOf(payload: unknown): AttackAlert | undefined {
    if (typeof payload !== "object" || payload === null) return undefined
    const fields = payload as Record<string, unknown>
    if (fields.kind !== "attack") return undefined
    const {send, victim, attacker, tiles, ground, lat, lon, zoom} = fields
    if (typeof send !== "string" || send === "" || typeof victim !== "string" || typeof attacker !== "string") return undefined
    if (typeof tiles !== "number" || !Number.isFinite(tiles)) return undefined
    const alert: AttackAlert = {send, victim, attacker, tiles, ground: typeof ground === "string" ? ground : ""}
    if (typeof lat === "number" && typeof lon === "number" && typeof zoom === "number") alert.view = {lat, lon, zoom}
    return alert
}

// Where a tap on the alert opens the game: at the attack, as the Discord ping's link, with the send to tell.
export function alertPath(alert: AttackAlert): string {
    const params = new URLSearchParams()
    if (alert.view) {
        params.set("lat", String(alert.view.lat))
        params.set("lon", String(alert.view.lon))
        params.set("zoom", String(alert.view.zoom))
    }
    params.set(PUSH_PARAM, alert.send)
    return `/play?${params}`
}

// The send whose alert opened this page.
export function pushOpenedOf(url: URL): string | undefined {
    const send = url.searchParams.get(PUSH_PARAM)?.trim()
    return send ? send : undefined
}

export function withoutPushOpened(url: URL): URL {
    const stripped = new URL(url)
    stripped.searchParams.delete(PUSH_PARAM)
    return stripped
}
