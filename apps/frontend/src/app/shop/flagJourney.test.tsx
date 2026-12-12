// @vitest-environment jsdom
import {StrictMode} from "react"
import {act, cleanup, fireEvent, render, renderHook, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {ShopReport} from "../../backends/journeyBackend.ts"
import type {Shop} from "../../backends/shop.ts"
import {FlagCatalog} from "../../domain/flags.ts"
import type {Checkout} from "../../domain/shopReturn.ts"
import {CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlags} from "../flags/flagsStore.ts"
import FlagSubmissionEntry from "../flags/FlagSubmissionEntry.tsx"
import {useMailVisit, visitFromMail} from "../flags/mailVisit.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {reportShopTo} from "./journey.ts"
import PlanOffer from "./PlanOffer.tsx"
import ShopPlace from "./ShopPlace.tsx"
import {makeFlag, openShopDoor, useShopPanel} from "./shopPanelStore.ts"
import {rememberDeparture, returnFromShop, visitFromShop} from "./shopReturn.ts"
import {useShop} from "./shopStore.ts"

const plans = [{plan: "week", amount: 400, currency: "eur", renews: false}] as const
const coins: CoinsBackend = {
    readBalance: vi.fn(), readOffers: vi.fn(), buy: vi.fn(), readFlagTime: vi.fn(), buyFlagTime: vi.fn(),
}
const reports: ShopReport[] = []
const sightings = new Map<Element, (ratio: number) => void>()

beforeEach(() => {
    reportShopTo(async (report) => { reports.push(report) })
    vi.stubGlobal("IntersectionObserver", class {
        private element?: Element

        constructor(private readonly callback: (seen: {isIntersecting: boolean, intersectionRatio: number}[]) => void) {}

        observe(element: Element) {
            this.element = element
            sightings.set(element, (ratio) => this.callback([{isIntersecting: ratio > 0, intersectionRatio: ratio}]))
        }

        disconnect() {
            if (this.element) sightings.delete(this.element)
        }
    })
})

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.unstubAllGlobals()
    reportShopTo(undefined)
    reports.length = 0
    sightings.clear()
    sessionStorage.clear()
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    useFlags.setState(useFlags.getInitialState(), true)
    useCoins.setState(useCoins.getInitialState(), true)
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
    useShop.setState(useShop.getInitialState(), true)
    useShopPanel.setState(useShopPanel.getInitialState(), true)
})

describe("flag journeys", () => {
    it("records visible surfaces once, a single preview while typing and only a successful guest return", () => {
        useShop.setState({plans})
        useFlagSubmissions.setState({who: "guest"})
        openShopDoor()
        const view = render(<StrictMode><ShopPlace backend={coins}/></StrictMode>)
        const sight = (selector: string) => sightings.get(document.querySelector(selector)!)!
        const panel = sight(".shop-panel")
        const hero = sight(".world-stage")
        panel(0)
        hero(0.01)
        expect(reports).toEqual([])
        panel(1)
        hero(1)
        hero(1)
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "  "}})
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "Private"}})
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "Private hometown"}})
        fireEvent.click(screen.getByRole("button", {name: "Plans"}))
        expect(reports.map(r => r.event)).toEqual(["visit", "impression", "preview"])
        sight(".shop-panel-tickets")(1)
        fireEvent.click(screen.getByRole("button", {name: "Make my flag"}))
        view.unmount()
        useFlagForm.setState(useFlagForm.getInitialState(), true)
        useFlagSubmissions.setState({who: "player", read: true})
        render(<StrictMode><ShopPlace backend={coins} afterSignIn/></StrictMode>)

        expect(reports.map(r => r.event)).toEqual(["visit", "impression", "preview", "detail", "auth_return"])
        expect(reports.every(r => r.entry === "menu")).toBe(true)
        expect(JSON.stringify(reports)).not.toContain("Private")
        expect(useFlagForm.getState().entry).toBe("menu")
    })

    it("does not count the same visit or impression again after a balance and catalog refresh", async () => {
        useShop.setState({plans})
        useFlagSubmissions.setState({who: "player"})
        openShopDoor()
        render(<ShopPlace backend={coins}/>)
        for (const seen of Array.from(sightings.values())) seen(1)
        await act(async () => {
            useCoins.setState({balance: 55})
            useShop.setState({plans: [...plans]})
        })
        expect(sightings.size).toBe(0)
        expect(reports.map(r => r.event).sort()).toEqual(["impression", "visit"])
    })

    it("does not count the picker button if the player leaves before seeing it", () => {
        useFlagSubmissions.setState({who: "guest"})
        const view = render(<FlagSubmissionEntry/>)
        const stale = sightings.get(screen.getByRole("button"))!
        view.unmount()
        stale(1)
        expect(reports).toEqual([])
        render(<FlagSubmissionEntry/>)
        const button = screen.getByRole("button")
        sightings.get(button)!(1)
        fireEvent.click(button)
        expect(reports).toMatchObject([{entry: "country", product: "flag", event: "exposure"}])
        expect(useFlagForm.getState().entry).toBe("country")
    })

    it.each(["draft", "claim"])("restores a picker %s once after provider sign-in without inventing a plan", (kind) => {
        const code = "r-k3p9x2ma0b"
        const picture = {url: "https://test.invalid/private.png", width: 768, height: 512, stretch: false, focusX: 0.5, focusY: 0.5}
        if (kind === "claim") useFlags.setState({catalog: FlagCatalog.BUILT_IN.withFlags([
            {code, name: "Bavaria", closed: true, sold: {picture, endsAt: 1, closedAt: 1}},
        ])})
        useFlagSubmissions.setState({who: "guest"})
        const view = render(<><ShopPlace backend={coins}/><FlagSubmissionEntry search=" Bavaria " unmatched/></>)
        fireEvent.click(screen.getByRole("button"))
        view.unmount()
        useFlagForm.setState(useFlagForm.getInitialState(), true)
        useFlagSubmissions.setState({who: "nobody"})
        const arrived = render(<StrictMode><ShopPlace backend={coins} afterSignIn/></StrictMode>)
        expect(useFlagForm.getState().shown).toBe(false)
        act(() => useFlagSubmissions.setState({who: "player", read: true}))
        expect(useFlagForm.getState()).toMatchObject(kind === "claim"
            ? {entry: "country", step: {kind: "flag", flag: code}}
            : {entry: "country", step: {kind: "make"}, draft: {name: "Bavaria"}})
        expect(useShop.getState().chosen).toBeUndefined()
        arrived.unmount()
        useFlagForm.getState().close()
        render(<ShopPlace backend={coins} afterSignIn/>)
        expect(useFlagForm.getState().shown).toBe(false)
        expect(reports).toMatchObject([{entry: "country", product: "flag", event: "auth_return"}])
        expect(JSON.stringify(reports)).not.toMatch(/Bavaria|k3p9x2ma0b/)
    })

    it("lets a fresh draft take precedence only over a cached checkout, while still protecting the payment", async () => {
        const id = "04c5a650-d54f-4f84-9640-5d4fb63f91b2"
        rememberDeparture(id)
        useFlagSubmissions.setState({who: "guest"})
        makeFlag("Kraków", "week", "menu")
        useFlagForm.getState().close()
        const old = {id: "private", name: "Other", flag: "", state: "approved" as const, submittedAt: 1, decidedAt: 2, paid: false}
        useFlagSubmissions.setState({who: "player", read: true, submissions: [old]})
        const buyer = {state: () => ({kind: "ready" as const, offered: [], me: {linked: ["google" as const]}}),
            subscribe: () => () => {}}
        const pending: Checkout = {state: "pending", target: {kind: "submission", id: old.id}, plan: "month"}
        const back = visitFromShop(new URL("https://test.invalid/play"))!
        expect(back.fromAddress).toBeUndefined()
        const stop = returnFromShop(back, {myCheckout: async () => pending}, buyer, sessionStorage, true)
        await act(async () => {})
        expect(useFlagForm.getState().shown).toBe(false)
        expect(useShop.getState().awaiting).toMatchObject({target: pending.target, state: "pending"})
        render(<ShopPlace backend={coins} afterSignIn/>)
        expect(useFlagForm.getState()).toMatchObject({entry: "menu", draft: {name: "Kraków"}})
        expect(useShop.getState().chosen).toBe("week")
        expect(reports).toMatchObject([{entry: "menu", event: "auth_return"}])
        stop()

        cleanup()
        useFlagForm.getState().close()
        useFlagSubmissions.setState({who: "guest"})
        makeFlag("Madrid", "week", "menu")
        useFlagForm.getState().close()
        useFlagSubmissions.setState({who: "player"})
        const fresh = visitFromShop(new URL(`https://test.invalid/play?shop=cancelled&checkout=${id}`))!
        expect(fresh.fromAddress).toBe(true)
        const finish = returnFromShop(fresh, {myCheckout: async () => pending}, buyer, sessionStorage, true)
        await act(async () => {})
        render(<ShopPlace backend={coins} afterSignIn={false}/>)
        expect(useFlagForm.getState().step).toMatchObject({kind: "pay", submission: old})
        expect(reports.map(report => report.event)).toEqual(["auth_return", "cancel"])
        finish()
    })

    it("ignores expired pickup and mail intents even after a successful login", () => {
        vi.useFakeTimers()
        useFlagSubmissions.setState({who: "guest"})
        makeFlag("Expired", undefined, "country")
        const opens = visitFromMail({opens: {kind: "flags"}}, {clicked: vi.fn()})
        const first = renderHook(() => useMailVisit(opens))
        first.unmount()
        useFlagForm.getState().close()
        vi.advanceTimersByTime(15 * 60_000)
        useFlagSubmissions.setState({who: "player"})
        render(<ShopPlace backend={coins} afterSignIn/>)
        expect(useFlagForm.getState().shown).toBe(false)
        renderHook(() => useMailVisit(opens, sessionStorage, true))
        expect(useFlagForm.getState().entry).toBe("mail")
        expect(reports).toEqual([])
    })

    it("counts a mail guest's provider return once, never a second boot", () => {
        const clicks = {clicked: vi.fn()}
        const landing = visitFromMail({opens: {kind: "flags"}}, clicks)
        useFlagSubmissions.setState({who: "guest"})
        const away = renderHook(() => useMailVisit(landing))
        away.unmount()
        useFlagForm.getState().close()
        useFlagSubmissions.setState({who: "nobody"})
        const resumed = visitFromMail(undefined, clicks)
        const view = renderHook(() => useMailVisit(resumed, sessionStorage, true), {wrapper: StrictMode})
        expect(reports).toEqual([])
        act(() => useFlagSubmissions.setState({who: "player"}))
        expect(useFlagForm.getState().entry).toBe("mail")
        view.unmount()
        renderHook(() => useMailVisit(resumed, sessionStorage, true))
        expect(reports).toMatchObject([{entry: "mail", product: "flag", event: "auth_return"}])
    })

    it("counts Pay once and a real handoff only after the request succeeds", async () => {
        let finish!: (page: {url: string}) => void
        const shop: Shop = {
            catalog: vi.fn(), myCheckout: vi.fn(), myRenewals: vi.fn(), stopRenewal: vi.fn(),
            checkout: vi.fn(() => new Promise<{url: string}>(resolve => { finish = resolve })),
        }
        useFlagForm.getState().openMail({kind: "flags"})
        render(<PlanOffer shop={shop} plans={plans} target={{kind: "flag", flag: "private-flag"}}
                          starts="paid" toCheckout={vi.fn()}/>)
        const pay = screen.getByRole("button", {name: "Pay €4"})
        fireEvent.click(pay)
        expect(reports).toEqual([])
        fireEvent.click(screen.getByRole("checkbox"))
        fireEvent.click(pay)
        fireEvent.click(pay)
        expect(reports).toMatchObject([{event: "intent", product: "flag.week", entry: "mail", promo: false}])
        await act(async () => finish({url: "https://checkout.invalid/private-url"}))
        expect(reports[1]).toMatchObject({event: "checkout", product: "flag.week", entry: "mail"})
        expect(JSON.stringify(reports)).not.toContain("private")
    })

    it("counts a verified pending cancel URL once, never a reload, pending review or paid result", async () => {
        const id = "04c5a650-d54f-4f84-9640-5d4fb63f91b2"
        const page = new URL(`https://test.invalid/play?shop=cancelled&checkout=${id}`)
        const pending: Checkout = {state: "pending", target: {kind: "submission", id: "private"}, plan: "month"}
        const buyer = {state: () => ({kind: "ready" as const, offered: [], me: {linked: ["google" as const]}}),
            subscribe: () => () => {}}
        for (const visit of [visitFromShop(page)!, visitFromShop(new URL(page.origin))!, rememberDeparture(id)]) {
            const stop = returnFromShop(visit, {myCheckout: async () => pending}, buyer)
            await act(async () => {})
            stop()
        }
        const stop = returnFromShop(visitFromShop(page)!, {myCheckout: async () => ({...pending, state: "paid"})}, buyer)
        await act(async () => {})
        stop()
        expect(reports).toMatchObject([{event: "cancel", product: "flag.month"}])
        expect(JSON.stringify(reports)).not.toContain(id)
    })
})
