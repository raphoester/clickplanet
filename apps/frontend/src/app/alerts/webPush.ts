import {BrowserPush, NO_PUSH, PushBackend, PushOffer} from "../../backends/push.ts"
import {Device, PushAsks} from "../../backends/pushAsks.ts"
import type {PushWords} from "../../sw/alertText.ts"

// unknown: not read yet. unsupported: this browser cannot take a push, or the server offers none: no card, no switch.
// blocked: the browser denies this site's notifications.
export type PushState = "unknown" | "unsupported" | "off" | "on" | "blocked"

// What a Yes or the switch ends in. dismissed: the prompt closed with no answer.
export type TurnedOn = "on" | "blocked" | "dismissed"

export type HeldPush = {
    endpoint: string
    // The applicationServerKey it was made with.
    key: Uint8Array | undefined
    json: BrowserPush
    unsubscribe(): Promise<unknown>
}

// The browser's side: its permission, its push subscription and the service worker.
export interface PushBrowser {
    permission(): NotificationPermission

    requestPermission(): Promise<NotificationPermission>

    subscription(): Promise<HeldPush | undefined>

    subscribe(key: Uint8Array): Promise<HeldPush>

    // The words the service worker writes an alert with, in the page's language.
    tellWorker(words: PushWords): Promise<void>
}

export type WebPushOptions = {
    backend: PushBackend
    // undefined: no service worker, PushManager or Notification here (an iPhone's Safari outside the Home Screen).
    browser: PushBrowser | undefined
    asks: PushAsks
    device: Device
    language: () => string
    words: () => PushWords
}

// Attack alerts in this browser: the game's card or the switch asks the browser, subscribes, and tells the server.
export class WebPush {
    private offering?: Promise<PushOffer>

    constructor(private readonly options: WebPushOptions) {
    }

    public read = async (): Promise<PushState> => {
        const {browser} = this.options
        if (!browser) return "unsupported"
        if (!(await this.offer()).offered) return "unsupported"
        const permission = browser.permission()
        if (permission === "denied") return "blocked"
        if (permission !== "granted") return "off"
        return await browser.subscription() ? "on" : "off"
    }

    // A browser already subscribed is sent again: the server then holds this account, this language and this key.
    public refresh = async (): Promise<PushState> => {
        const state = await this.read()
        if (state === "on") await this.keep(await this.options.browser!.subscription())
        return state
    }

    // answered: the card's yes being kept. The browser's answer is told after it, never without it: auth refuses a
    // permission with no yes before it. The prompt is asked first, while the tap still counts as the player's gesture.
    public turnOn = async (answered?: Promise<void>): Promise<TurnedOn> => {
        const {browser, asks, device} = this.options
        if (!browser) return "blocked"
        const before = browser.permission()
        const permission = before === "default" ? await browser.requestPermission() : before
        if (answered && permission !== "default") {
            answered
                .then(() => asks.permit(permission === "granted", device))
                .catch((e: unknown) => console.error("failed to keep the browser's answer", e))
        }
        if (permission === "denied") return "blocked"
        if (permission !== "granted") return "dismissed"
        await this.keep(await browser.subscription())
        return "on"
    }

    public turnOff = async (): Promise<void> => {
        const held = await this.options.browser?.subscription()
        if (!held) return
        await held.unsubscribe()
        await this.options.backend.unsubscribe(held.endpoint)
    }

    // The flags' names the page knows now, given to the worker again: a sold flag's name comes after the load.
    public retell = async (): Promise<void> => {
        const {browser, words} = this.options
        if (!browser || browser.permission() !== "granted" || !(await browser.subscription())) return
        await browser.tellWorker(words())
    }

    public opened = (send: string): Promise<void> => this.options.backend.open(send)

    private offer(): Promise<PushOffer> {
        this.offering ??= this.options.backend.offer().catch((e: unknown) => {
            console.error("could not read whether push alerts are offered", e)
            this.offering = undefined
            return NO_PUSH
        })
        return this.offering
    }

    private async keep(held: HeldPush | undefined): Promise<void> {
        const {backend, browser, device, language, words} = this.options
        const key = keyOf((await this.offer()).key)
        let push = held
        // A key the server changed: the old subscription cannot be sent to any more.
        if (push && push.key && !sameBytes(push.key, key)) {
            await push.unsubscribe()
            await backend.unsubscribe(push.endpoint).catch((e: unknown) => console.error("could not forget the old browser", e))
            push = undefined
        }
        push ??= await browser!.subscribe(key)
        await browser!.tellWorker(words()).catch((e: unknown) => console.error("could not give the worker its words", e))
        await backend.subscribe(push.json, device, language())
    }
}

export function keyOf(base64url: string): Uint8Array {
    const base64 = base64url.replace(/-/g, "+").replace(/_/g, "/")
    const padded = base64 + "=".repeat((4 - base64.length % 4) % 4)
    return Uint8Array.from(atob(padded), (c) => c.charCodeAt(0))
}

function sameBytes(a: Uint8Array, b: Uint8Array): boolean {
    return a.length === b.length && a.every((byte, i) => byte === b[i])
}
