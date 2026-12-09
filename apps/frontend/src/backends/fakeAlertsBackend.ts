import {AlertsBackend, DiscordLink} from "./alerts.ts"
import {BrowserPush, PushBackend, PushOffer} from "./push.ts"
import type {Device} from "./pushAsks.ts"

const FAKE_SERVER_URL = "https://discord.com/channels/@me"

// A real key, so the browser's own pushManager.subscribe takes it; no server holds its private half, so nothing is ever
// sent to it. pushAttack() in the console shows an alert through the service worker instead (docs/web-push.md).
export const FAKE_VAPID_KEY = "BHPXuzFrfzwhhSIlL8fPw27TqzxnPtlCcUVoaZ0fLBtNSjTNSPfWHsIZjggn0XBug5z2-vW2MmbkYfR6Toa2m8g"

export type FakeBrowser = BrowserPush & {device: Device, language: string}

// Offered, and linked once the fake account signed in with a provider: in fake mode every sign-in is the Discord one.
// As the backend's, the join lands joinLandsMs after the first read that finds the account signed in.
export class FakeAlertsBackend implements AlertsBackend, PushBackend {
    private signedInAt?: number
    public readonly browsers = new Map<string, FakeBrowser>()
    public readonly opened: string[] = []

    constructor(
        private readonly signedIn: () => Promise<boolean>,
        private readonly joinLandsMs = 0,
        private readonly now: () => number = Date.now,
    ) {
    }

    public async discordLink(): Promise<DiscordLink> {
        const signedIn = await this.signedIn()
        this.signedInAt = signedIn ? this.signedInAt ?? this.now() : undefined
        const linked = this.signedInAt !== undefined && this.now() - this.signedInAt >= this.joinLandsMs
        return {offered: true, linked, serverUrl: FAKE_SERVER_URL}
    }

    public async offer(): Promise<PushOffer> {
        return {offered: true, key: FAKE_VAPID_KEY}
    }

    public async subscribe(browser: BrowserPush, device: Device, language: string): Promise<void> {
        this.browsers.set(browser.endpoint, {...browser, device, language})
    }

    public async unsubscribe(endpoint: string): Promise<void> {
        this.browsers.delete(endpoint)
    }

    public async open(send: string): Promise<void> {
        if (!this.opened.includes(send)) this.opened.push(send)
    }
}
