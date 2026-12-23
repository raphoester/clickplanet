// @vitest-environment jsdom
import {StrictMode} from "react"
import {act, cleanup, renderHook} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import {RecordJourneyRequest} from "../../gen/grpc/shop/v1/journey_pb.ts"
import {WalletPaymentMethod} from "../../gen/grpc/shop/v1/wallet_pb.ts"
import {shopReporter, ShopReport} from "../../backends/journeyBackend.ts"
import {SESSION_HEADER} from "../../backends/session.ts"
import {acceptedClicks} from "../clicks/acceptedClicks.ts"
import {MAIL_KEY} from "../flags/mailVisit.ts"
import {reportShopTo, trackShop} from "./journey.ts"
import {useShopEligibility} from "./useShopEligibility.ts"
import {useShop} from "./shopStore.ts"

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
    reportShopTo(undefined)
    sessionStorage.clear()
    useShop.setState(useShop.getInitialState(), true)
})

function capture() {
    const reports: ShopReport[] = []
    const send = async (report: ShopReport) => { reports.push(report) }
    reportShopTo(send)
    return {send, reports}
}

describe("the shop journey", () => {
    it("keeps a short-lived random id through login and sends only the channel for a mail link", () => {
        vi.useFakeTimers()
        const {send, reports} = capture()
        const mail = crypto.randomUUID()
        sessionStorage.setItem(MAIL_KEY, mail)
        trackShop("auth_required", {entry: "mail", product: "pack.pl"})
        reportShopTo(send)
        trackShop("auth_return")
        expect(reports[0].journeyId).toBe(reports[1].journeyId)
        expect(reports[0].eventId).not.toBe(reports[1].eventId)
        expect(reports[0].source).toBe("mail")
        expect(JSON.stringify(reports)).not.toContain(mail)
        vi.advanceTimersByTime(30 * 60_000)
        trackShop("cancel")
        expect(reports[2].journeyId).not.toBe(reports[0].journeyId)
        expect(localStorage.length).toBe(0)
    })

    it("suppresses duplicate display effects within a turn and keeps repeated actions", async () => {
        const {reports} = capture()
        for (const product of ["flag", "flag", "flag.year"] as const) trackShop("impression", {product})
        await Promise.resolve()
        trackShop("impression", {product: "flag"})
        trackShop("intent", {product: "flag"})
        trackShop("intent", {product: "flag"})
        expect(reports.map(r => r.event)).toEqual(["impression", "impression", "impression", "intent", "intent"])
    })

    it("can play through unavailable storage, randomness and rejected or throwing transports", async () => {
        vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => { throw new Error() })
        vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => { throw new Error() })
        const {reports} = capture()
        trackShop("intent", {product: "flag"})
        trackShop("checkout", {product: "flag"})
        expect(reports[0].journeyId).toBe(reports[1].journeyId)
        reportShopTo(() => { throw new Error() })
        trackShop("auth_return")
        reportShopTo(async () => { throw new Error() })
        trackShop("auth_return")
        await Promise.resolve()
        vi.stubGlobal("crypto", undefined)
        trackShop("auth_return")
    })

    it("sends a bounded keepalive POST only with a held token, on the auth connection pool", async () => {
        const sent: RequestInit[] = []
        vi.stubGlobal("fetch", async (_input: string, init: RequestInit) => {
            sent.push(init)
            return new Response(new Uint8Array(), {headers: {"content-type": "application/proto"}})
        })
        const heldIdentity = vi.fn<() => string | undefined>().mockReturnValueOnce(undefined).mockReturnValue("held")
        const send = shopReporter("https://example.test", {heldIdentity})
        const r: ShopReport = {event: "visit", eventId: crypto.randomUUID(), journeyId: crypto.randomUUID(), device: "iphone", source: "unknown"}
        await send(r)
        expect(sent).toHaveLength(0)
        await Promise.all(Array.from({length: 50}, () => send(r)))
        expect(sent).toHaveLength(16)
        expect(sent[0]).toMatchObject({method: "POST", keepalive: true, credentials: "include"})
        expect(new Headers(sent[0].headers).get(SESSION_HEADER)).toBe("held")
        expect(RecordJourneyRequest.fromBinary(sent[0].body as Uint8Array)).toMatchObject(r)
    })

    it("sends the payment method of a Shekels checkout as the wire's enum", async () => {
        const sent: RequestInit[] = []
        vi.stubGlobal("fetch", async (_input: string, init: RequestInit) => {
            sent.push(init)
            return new Response(new Uint8Array(), {headers: {"content-type": "application/proto"}})
        })
        reportShopTo(shopReporter("https://example.test", {heldIdentity: () => "held"}))
        trackShop("checkout", {product: "shekels", method: "phoneCredit"})
        trackShop("checkout", {product: "shekels"})
        await vi.waitFor(() => expect(sent).toHaveLength(2))
        const [voucher, card] = sent.map(init => RecordJourneyRequest.fromBinary(init.body as Uint8Array))
        expect(voucher).toMatchObject({event: "checkout", product: "shekels", method: WalletPaymentMethod.PHONE_CREDIT})
        expect(card.method).toBe(WalletPaymentMethod.UNSPECIFIED)
    })

    it("lets a return use the token the game resumes after sign-in without minting one", async () => {
        const stop = vi.fn()
        let resumed: ((token: string) => void) | undefined
        const send = shopReporter("https://example.test", {
            heldIdentity: () => undefined,
            listenForTokens: listener => { resumed = listener; return stop },
        })
        const sent: RequestInit[] = []
        vi.stubGlobal("fetch", async (_input: string, init: RequestInit) => {
            sent.push(init)
            return new Response(new Uint8Array(), {headers: {"content-type": "application/proto"}})
        })
        const pending = send({event: "auth_return", eventId: crypto.randomUUID(), journeyId: crypto.randomUUID(), device: "desktop", source: "unknown"})
        expect(sent).toHaveLength(0)
        resumed?.("new")
        await pending
        expect(stop).toHaveBeenCalledOnce()
        expect(new Headers(sent[0].headers).get(SESSION_HEADER)).toBe("new")
    })

    it("counts a first accepted take with an offer for each UTC day and account", () => {
        vi.useFakeTimers()
        vi.setSystemTime(new Date("2026-12-01T23:59:59Z"))
        const {reports} = capture()
        const clicks = acceptedClicks()
        const {rerender, unmount} = renderHook((id: string) => useShopEligibility(clicks.listenForClicks, id),
            {initialProps: "guest", wrapper: StrictMode})
        const accept = (took = true) => act(() => clicks.record({country: "pl", took}))
        accept()
        useShop.setState({plans: [{plan: "week", amount: 400, currency: "eur", renews: false}]})
        accept(false)
        expect(reports).toHaveLength(0)
        accept()
        accept()
        vi.advanceTimersByTime(1000)
        accept()
        rerender("registered")
        accept()
        unmount()
        vi.advanceTimersByTime(86_400_000)
        accept()
        expect(reports.map(r => r.event)).toEqual(["eligible", "eligible", "eligible"])
    })
})
