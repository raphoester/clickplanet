// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import html from "../../../emails.html?raw"
import {EmailKeyBackend} from "../../backends/emails.ts"
import {FakeEmailsBackend} from "../../backends/fakeEmailsBackend.ts"
import {emailsPage} from "./emailsPage.ts"

const KEY = "0123456789abcdef0123456789abcdef"

afterEach(() => vi.restoreAllMocks())

function opened(key: string | null, backend: EmailKeyBackend = new FakeEmailsBackend()) {
    const page = new DOMParser().parseFromString(html, "text/html")
    emailsPage(page, key, backend)
    const step = () => [...page.querySelectorAll<HTMLElement>("[data-step]")].filter((e) => !e.hidden).map((e) => e.dataset.step)
    const button = (name: string) => [...page.querySelectorAll("button")].find((b) => b.textContent === name) as HTMLButtonElement
    const failure = () => page.querySelector<HTMLElement>("[data-failure]") as HTMLElement
    const backOn = () => page.querySelector<HTMLElement>("[data-back-on]") as HTMLElement
    return {page, step, button, failure, backOn}
}

describe("the /emails page", () => {
    it("opens on its one button and stops nothing on load: mail scanners open links before people do", () => {
        const backend = {stop: vi.fn(), resume: vi.fn()}

        const {step, button} = opened(KEY, backend)

        expect(step()).toEqual(["ask"])
        expect(button("Stop marketing emails")).toBeDefined()
        expect(backend.stop).not.toHaveBeenCalled()
    })

    it("stops the emails on the press, says Done and offers them back", async () => {
        const backend = new FakeEmailsBackend()
        const {step, button, backOn} = opened(KEY, backend)

        button("Stop marketing emails").click()

        await vi.waitFor(() => expect(step()).toEqual(["stopped"]))
        expect(await backend.emailsOn()).toBe(false)

        button("Turn them back on").click()

        await vi.waitFor(() => expect(step()).toEqual(["ask"]))
        expect(backOn().hidden).toBe(false)
        expect(await backend.emailsOn()).toBe(true)
    })

    it("reads a plain line for no key, or one that is not a key's shape, with no call", () => {
        for (const key of [null, "", "not-a-key", KEY.toUpperCase()]) {
            const backend = {stop: vi.fn(), resume: vi.fn()}

            expect(opened(key, backend).step(), String(key)).toEqual(["unknown"])
            expect(backend.stop).not.toHaveBeenCalled()
        }
    })

    it("reads the same line for a key the server does not know, once pressed", async () => {
        const {step, button} = opened(KEY, {stop: vi.fn(async () => "unknown" as const), resume: vi.fn()})

        button("Stop marketing emails").click()

        await vi.waitFor(() => expect(step()).toEqual(["unknown"]))
    })

    it("says a press failed and stays, so the player may press again", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const stop = vi.fn().mockRejectedValueOnce(new Error("down")).mockResolvedValueOnce("done")
        const {step, button, failure} = opened(KEY, {stop, resume: vi.fn()})

        button("Stop marketing emails").click()
        await vi.waitFor(() => expect(failure().hidden).toBe(false))
        expect(step()).toEqual(["ask"])
        expect(button("Stop marketing emails").disabled).toBe(false)

        button("Stop marketing emails").click()
        await vi.waitFor(() => expect(step()).toEqual(["stopped"]))
        expect(failure().hidden).toBe(true)
    })

    it("is kept out of search engines, sends its address to no link, and loads no analytics", () => {
        const {page} = opened(KEY)

        expect(page.querySelector('meta[name="robots"]')?.getAttribute("content")).toBe("noindex")
        expect(page.querySelector('meta[name="referrer"]')?.getAttribute("content")).toBe("no-referrer")
        expect(html).not.toContain("cloudflareinsights")
    })
})
