// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {renderHook} from "@testing-library/react"
import {MailOpens} from "../../domain/mailLink.ts"
import {useFlagForm} from "./flagFormStore.ts"
import {MAIL_KEY, MAIL_OPENS_KEY, useMailVisit, visitFromMail, visitSource} from "./mailVisit.ts"
import {useFlagSubmissions} from "./submissionsStore.ts"

const SUBMISSION = "67a7dec1-69c9-440c-a492-f2b28f6c3a86"
const MAIL = "e1856fcf-a624-4763-b17c-ee36620bafc7"

class TabStorage implements Storage {
    private items = new Map<string, string>()
    get length() { return this.items.size }
    clear() { this.items.clear() }
    getItem(key: string) { return this.items.get(key) ?? null }
    key(index: number) { return [...this.items.keys()][index] ?? null }
    removeItem(key: string) { this.items.delete(key) }
    setItem(key: string, value: string) { this.items.set(key, value) }
}

afterEach(() => {
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
    vi.restoreAllMocks()
})

describe("visitFromMail", () => {
    it("tells promo the click once, keeps the mail in the tab and opens what the link opens", () => {
        const storage = new TabStorage()
        const clicks = {clicked: vi.fn(async () => {})}

        const opens = visitFromMail({mail: MAIL, opens: {kind: "submission", id: SUBMISSION}}, clicks, storage)

        expect(opens).toEqual({kind: "submission", id: SUBMISSION})
        expect(clicks.clicked).toHaveBeenCalledTimes(1)
        expect(clicks.clicked).toHaveBeenCalledWith(MAIL)
        expect(storage.getItem(MAIL_KEY)).toBe(MAIL)
    })

    it("opens again after a sign-in left the page, and tells promo nothing more", () => {
        const storage = new TabStorage()
        visitFromMail({mail: MAIL, opens: {kind: "flags"}}, {clicked: vi.fn(async () => {})}, storage)
        const clicks = {clicked: vi.fn(async () => {})}

        expect(visitFromMail(undefined, clicks, storage)).toEqual({kind: "flags"})
        expect(clicks.clicked).not.toHaveBeenCalled()
        expect(storage.getItem(MAIL_KEY), "the visit's mail stays through the sign-in").toBe(MAIL)
    })

    it("keeps the link working with no storage, and a click promo missed is no failure", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const clicks = {clicked: vi.fn(async () => { throw new Error("down") })}

        expect(visitFromMail({mail: MAIL, opens: {kind: "flags"}}, clicks, null)).toEqual({kind: "flags"})
        await Promise.resolve()
        expect(visitFromMail(undefined, clicks, null)).toBeUndefined()
    })
})

describe("useMailVisit", () => {
    it("opens the flow, and forgets the link once it lands", () => {
        const storage = new TabStorage()
        const opens: MailOpens = {kind: "flags"}
        storage.setItem(MAIL_OPENS_KEY, JSON.stringify(opens))

        renderHook(() => useMailVisit(opens, storage))
        expect(useFlagForm.getState().shown).toBe(true)
        expect(useFlagForm.getState().step).toEqual({kind: "door", to: "hub"})
        expect(storage.getItem(MAIL_OPENS_KEY), "a guest's sign-in leaves it waiting").not.toBeNull()

        useFlagSubmissions.setState({submissions: [], held: [], read: true})
        useFlagForm.getState().land()
        expect(storage.getItem(MAIL_OPENS_KEY)).toBeNull()
    })

    it("forgets the link once the player closes the flow", () => {
        const storage = new TabStorage()
        storage.setItem(MAIL_OPENS_KEY, JSON.stringify({kind: "flags"}))
        const opens: MailOpens = {kind: "flags"}

        renderHook(() => useMailVisit(opens, storage))
        useFlagForm.getState().close()

        expect(storage.getItem(MAIL_OPENS_KEY)).toBeNull()
    })
})

describe("visitSource", () => {
    it("tags every checkout of the visit a mail's link started with the mail, through a sign-in", () => {
        const storage = new TabStorage()
        visitFromMail({mail: MAIL, opens: {kind: "submission", id: SUBMISSION}}, {clicked: vi.fn(async () => {})}, storage)

        expect(visitSource(storage)).toBe(`mail:${MAIL}`)
        visitFromMail(undefined, {clicked: vi.fn(async () => {})}, storage)
        expect(visitSource(storage), "back from Google's, Discord's or Stripe's page").toBe(`mail:${MAIL}`)
    })

    it("tags none in a visit no mail's link started, nor with what the tab holds that is no mail", () => {
        const storage = new TabStorage()
        expect(visitSource(storage)).toBeUndefined()
        visitFromMail({opens: {kind: "flags"}}, {clicked: vi.fn(async () => {})}, storage)
        expect(visitSource(storage), "a link that carried no mail").toBeUndefined()
        storage.setItem(MAIL_KEY, "mail x")
        expect(visitSource(storage)).toBeUndefined()
        expect(visitSource(null), "no storage").toBeUndefined()
    })
})
