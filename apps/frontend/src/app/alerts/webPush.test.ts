import {describe, expect, it, vi} from "vitest"
import {FakeAlertsBackend, FAKE_VAPID_KEY} from "../../backends/fakeAlertsBackend.ts"
import {FakePushAsks} from "../../backends/fakePushAsks.ts"
import type {PushBackend} from "../../backends/push.ts"
import type {PushWords} from "../../sw/alertText.ts"
import {HeldPush, keyOf, PushBrowser, WebPush} from "./webPush.ts"

const WORDS: PushWords = {locale: "en", title: "{flag}", body: "{attacker}", bodyNowhere: "{attacker}", flags: {}}

class FakeBrowser implements PushBrowser {
    held?: HeldPush
    told: PushWords[] = []
    subscribed = 0
    prompts = 0

    constructor(public granted: NotificationPermission, public answer: NotificationPermission = granted) {
    }

    permission = () => this.granted
    requestPermission = async () => {
        this.prompts++
        this.granted = this.answer
        return this.answer
    }
    subscription = async () => this.held
    subscribe = async (key: Uint8Array) => {
        this.subscribed++
        this.held = this.heldWith(`https://fcm.googleapis.com/fcm/send/${this.subscribed}`, key)
        return this.held
    }
    tellWorker = async (words: PushWords) => void this.told.push(words)

    heldWith(endpoint: string, key: Uint8Array): HeldPush {
        return {
            endpoint, key, json: {endpoint, p256dh: "p256dh", auth: "auth"},
            unsubscribe: async () => {
                this.held = undefined
            },
        }
    }
}

function pushWith(browser: PushBrowser | undefined, backend: PushBackend & Partial<FakeAlertsBackend> = new FakeAlertsBackend(async () => false)) {
    const asks = new FakePushAsks()
    const push = new WebPush({backend, browser, asks, device: "android", language: () => "fr", words: () => WORDS})
    return {push, asks, backend}
}

const notOffered = (): PushBackend => ({
    offer: async () => ({offered: false, key: ""}),
    subscribe: vi.fn(), unsubscribe: vi.fn(), open: vi.fn(),
})

describe("WebPush", () => {
    it("gives the worker its words again only where this browser is subscribed", async () => {
        const off = new FakeBrowser("granted")
        await pushWith(off).push.retell()
        expect(off.told).toEqual([])

        const on = new FakeBrowser("granted")
        await on.subscribe(keyOf(FAKE_VAPID_KEY))
        await pushWith(on).push.retell()
        expect(on.told).toEqual([WORDS])
    })

    it("reads no support where the browser has no push, or the server offers none", async () => {
        expect(await pushWith(undefined).push.read()).toBe("unsupported")
        expect(await pushWith(new FakeBrowser("default"), notOffered()).push.read()).toBe("unsupported")
    })

    it("reads the browser's own state", async () => {
        expect(await pushWith(new FakeBrowser("default")).push.read()).toBe("off")
        expect(await pushWith(new FakeBrowser("denied")).push.read()).toBe("blocked")
        expect(await pushWith(new FakeBrowser("granted")).push.read()).toBe("off")
        const subscribed = new FakeBrowser("granted")
        await subscribed.subscribe(keyOf(FAKE_VAPID_KEY))
        expect(await pushWith(subscribed).push.read()).toBe("on")
    })

    it("after the card's yes, asks the browser, tells its answer after the yes, and subscribes", async () => {
        const browser = new FakeBrowser("default", "granted")
        const {push, asks, backend} = pushWith(browser)
        let keep = () => {}
        const answered = new Promise<void>((resolve) => keep = resolve)

        expect(await push.turnOn(answered)).toBe("on")

        expect(browser.prompts).toBe(1)
        expect(asks.permissions).toEqual([])
        keep()
        await vi.waitFor(() => expect(asks.permissions).toEqual([{granted: true, device: "android"}]))
        expect([...backend.browsers!.values()]).toEqual([
            {endpoint: browser.held!.endpoint, p256dh: "p256dh", auth: "auth", device: "android", language: "fr"},
        ])
        expect(browser.held!.key).toEqual(keyOf(FAKE_VAPID_KEY))
        expect(browser.told).toEqual([WORDS])
    })

    it("tells a denied prompt, and subscribes nothing", async () => {
        const browser = new FakeBrowser("default", "denied")
        const {push, asks, backend} = pushWith(browser)

        expect(await push.turnOn(Promise.resolve())).toBe("blocked")

        await vi.waitFor(() => expect(asks.permissions).toEqual([{granted: false, device: "android"}]))
        expect(browser.subscribed).toBe(0)
        expect(backend.browsers!.size).toBe(0)
    })

    it("tells nothing of a prompt closed with no answer", async () => {
        const browser = new FakeBrowser("default", "default")
        const {push, asks} = pushWith(browser)

        expect(await push.turnOn(Promise.resolve())).toBe("dismissed")

        await new Promise((resolve) => setTimeout(resolve, 0))
        expect(asks.permissions).toEqual([])
        expect(browser.subscribed).toBe(0)
    })

    it("tells no answer from the switch, which follows no yes", async () => {
        const browser = new FakeBrowser("default", "granted")
        const {push, asks, backend} = pushWith(browser)

        expect(await push.turnOn()).toBe("on")

        await new Promise((resolve) => setTimeout(resolve, 0))
        expect(asks.permissions).toEqual([])
        expect(backend.browsers!.size).toBe(1)
    })

    it("turns off in the browser and on the server", async () => {
        const browser = new FakeBrowser("granted")
        const {push, backend} = pushWith(browser)
        await push.turnOn()

        await push.turnOff()

        expect(browser.held).toBeUndefined()
        expect(backend.browsers!.size).toBe(0)
        expect(await push.read()).toBe("off")
    })

    it("sends a subscription the browser holds again, in the page's language", async () => {
        const browser = new FakeBrowser("granted")
        await browser.subscribe(keyOf(FAKE_VAPID_KEY))
        const {push, backend} = pushWith(browser)

        expect(await push.refresh()).toBe("on")

        expect([...backend.browsers!.values()]).toMatchObject([{endpoint: browser.held!.endpoint, language: "fr"}])
        expect(browser.subscribed).toBe(1)
        expect(browser.told).toEqual([WORDS])
    })

    it("subscribes anew when the server's key changed", async () => {
        const browser = new FakeBrowser("granted")
        browser.held = browser.heldWith("https://fcm.googleapis.com/fcm/send/old", new Uint8Array([4, 1, 2]))
        const {push, backend} = pushWith(browser)
        await backend.subscribe(browser.held.json, "android", "fr")

        await push.refresh()

        expect([...backend.browsers!.keys()]).toEqual([browser.held!.endpoint])
        expect(browser.held!.endpoint).not.toContain("old")
    })

    it("sends nothing at a refresh while the browser holds no subscription", async () => {
        const {push, backend} = pushWith(new FakeBrowser("granted"))

        expect(await push.refresh()).toBe("off")

        expect(backend.browsers!.size).toBe(0)
    })

    it("tells the send whose alert was tapped", async () => {
        const {push, backend} = pushWith(new FakeBrowser("granted"))

        await push.opened("0193")

        expect(backend.opened).toEqual(["0193"])
    })
})
