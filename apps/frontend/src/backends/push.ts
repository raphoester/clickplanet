import type {Device} from "./pushAsks.ts"

export type PushOffer = {
    offered: boolean
    // The server's VAPID public key, base64url: the browser's applicationServerKey. Empty when not offered.
    key: string
}

export const NO_PUSH: PushOffer = {offered: false, key: ""}

// A browser's push subscription, as its toJSON() gives it.
export type BrowserPush = {
    endpoint: string
    p256dh: string
    auth: string
}

// The alerts module sends an attack alert to the browsers its flag's players subscribed (docs/web-push.md).
export interface PushBackend {
    offer(): Promise<PushOffer>

    // Kept for the caller's account, in its language; the same browser again moves to it.
    subscribe(browser: BrowserPush, device: Device, language: string): Promise<void>

    unsubscribe(endpoint: string): Promise<void>

    // The player tapped the alert of this send.
    open(send: string): Promise<void>
}
