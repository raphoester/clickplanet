import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {Shop} from "../../backends/shop.ts"
import type {Submission} from "../../domain/flagSubmissions.ts"
import type {Checkout, ShopReturn} from "../../domain/shopReturn.ts"
import type {AccountState} from "../account/accountStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {newestNews, useNews} from "../news/newsStore.ts"
import {PAID_READ_EVERY_MS, PAID_READ_FOR_MS, rememberDeparture, returnFromShop, ShopVisit, visitFromShop} from "./shopReturn.ts"
import {useShop} from "./shopStore.ts"

const ID = "04c5a650-d54f-4f84-9640-5d4fb63f91b2"
const PAGE = new URL("https://clickplanet.lol/play")
const approved: Submission = {id: "s-1", name: "Bavaria", flag: "", state: "approved", submittedAt: 1, decidedAt: 2, paid: false}
const opened: Submission = {...approved, state: "opened", flag: "r-k3p9x2ma0b"}
const paid: Checkout = {state: "paid", plan: "month", target: {kind: "submission", id: approved.id}}
const pending: Checkout = {...paid, state: "pending"}
const guest: AccountState = {kind: "ready", offered: ["google"], me: {linked: []}}
const player: AccountState = {kind: "ready", offered: ["google"], me: {linked: ["google"]}}
const refresh = vi.fn()
const news = () => newestNews(useNews.getState())

function setup(state: AccountState = player) {
    const data = new Map<string, string>()
    const storage = {
        setItem: (key: string, value: string) => data.set(key, value),
        getItem: (key: string) => data.get(key) ?? null,
        removeItem: (key: string) => data.delete(key),
    }
    const myCheckout = vi.fn<Shop["myCheckout"]>().mockResolvedValue(pending)
    let change = () => {}
    const account = {
        state: () => state,
        subscribe: (listener: () => void) => {
            change = listener
            return () => { change = () => {} }
        },
    }
    const sign = (next: AccountState) => {
        state = next
        change()
    }
    const from = (route: ShopReturn["route"] = "paid") => visitFromShop(new URL(`?shop=${route}&checkout=${ID}`, PAGE), storage)!
    const start = (visit: ShopVisit = from()) => returnFromShop(visit, {myCheckout}, account, storage)
    return {start, sign, myCheckout, storage, from}
}

beforeEach(() => {
    vi.useFakeTimers()
    refresh.mockClear()
    useFlagSubmissions.setState({refresh, submissions: [approved], read: true})
})

afterEach(() => {
    vi.useRealTimers()
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    useNews.setState(useNews.getInitialState(), true)
    useShop.setState(useShop.getInitialState(), true)
})

describe("a buyer back from Stripe", () => {
    it("never treats a legacy link as a receipt but still refreshes the player's waiting flags", async () => {
        const {start, myCheckout, storage} = setup()
        start(visitFromShop(new URL("?shop=paid", PAGE), storage)!)
        expect(news()).toMatchObject({back: "unconfirmed"})
        await vi.advanceTimersByTimeAsync(PAID_READ_EVERY_MS)
        expect(refresh).toHaveBeenCalledTimes(2)
        expect(myCheckout).not.toHaveBeenCalled()
        useFlagSubmissions.setState({submissions: [opened]})
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(refresh).toHaveBeenCalledTimes(2)
    })

    it("waits for the account, then for delayed confirmation, then reads the matching submission through its verdict", async () => {
        const {sign, start, myCheckout, storage} = setup({kind: "loading"})
        myCheckout.mockResolvedValueOnce(pending).mockResolvedValueOnce(paid)
        start()
        expect(myCheckout).not.toHaveBeenCalled()
        sign(player)
        expect(news()).toMatchObject({back: "checking"})
        await vi.advanceTimersByTimeAsync(1_000)
        expect(news()).toMatchObject({back: "pending"})
        expect(myCheckout).toHaveBeenCalledTimes(1)
        expect(visitFromShop(PAGE, storage)?.checkout).toBe(ID)
        await vi.advanceTimersByTimeAsync(1_000)
        expect(news()).toMatchObject({back: "paid"})
        expect(visitFromShop(PAGE, storage)).toBeUndefined()
        expect(refresh).toHaveBeenCalledTimes(1)
        useFlagSubmissions.setState({submissions: [{...approved, state: "waiting", paid: true}]})
        await vi.advanceTimersByTimeAsync(PAID_READ_EVERY_MS)
        expect(refresh).toHaveBeenCalledTimes(2)
        useFlagSubmissions.setState({submissions: [opened, {...approved, id: "s-2"}]})
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(refresh).toHaveBeenCalledTimes(2)
        expect(myCheckout).toHaveBeenCalledTimes(2)
    })

    it.each(["failed", "expired", "reversed"] as const)("shows a verified %s despite a paid URL, and stops", async (state) => {
        const {start, myCheckout, storage} = setup()
        myCheckout.mockResolvedValue({...paid, state})
        start()
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS * 2)
        expect(news()).toMatchObject({back: state})
        expect(visitFromShop(PAGE, storage)).toBeUndefined()
        expect(myCheckout).toHaveBeenCalledTimes(1)
    })

    it("does not mistake an expected refund for a completed one", async () => {
        const {start, myCheckout} = setup()
        myCheckout.mockResolvedValueOnce({...paid, state: "refundPending"}).mockResolvedValueOnce({...paid, state: "reversed"})
        start()
        await vi.advanceTimersByTimeAsync(0)
        expect(news()).toMatchObject({back: "refundPending"})
        expect(useShop.getState().awaiting?.state).toBe("refundPending")
        await vi.advanceTimersByTimeAsync(2_000)
        expect(news()).toMatchObject({back: "reversed"})
        expect(useShop.getState().awaiting).toBeUndefined()
    })

    it("restores a pending cancellation only after the buyer's own target is read and blocks a second payment", async () => {
        const {start, from, myCheckout} = setup()
        useFlagSubmissions.setState({read: false, submissions: []})
        myCheckout.mockResolvedValueOnce(pending).mockResolvedValueOnce({...paid, state: "expired"})
        start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        expect(useFlagForm.getState().shown).toBe(false)
        useFlagSubmissions.setState({read: true, submissions: [approved]})
        expect(useFlagForm.getState().step).toMatchObject({kind: "pay", submission: approved})
        expect(useShop.getState().chosen).toBe("month")
        expect(useShop.getState().awaiting?.target).toEqual(paid.target)
        await vi.advanceTimersByTimeAsync(2_000)
        expect(useShop.getState().awaiting).toBeUndefined()
        expect(news()).toMatchObject({back: "expired"})
    })

    it("closes only the restored pending offer once the payment lands", async () => {
        const {start, from, myCheckout} = setup()
        myCheckout.mockResolvedValueOnce(pending).mockResolvedValueOnce(paid)
        start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        expect(useFlagForm.getState().shown).toBe(true)
        await vi.advanceTimersByTimeAsync(2_000)
        expect(news()).toMatchObject({back: "paid"})
        expect(useFlagForm.getState().shown).toBe(false)
        expect(useShop.getState().awaiting).toBeUndefined()
    })

    it("does not interrupt a new draft when a pending payment lands", async () => {
        const {start, from, myCheckout} = setup()
        myCheckout.mockResolvedValueOnce(pending).mockResolvedValueOnce(paid)
        start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        useFlagForm.getState().open("Saxony")
        await vi.advanceTimersByTimeAsync(2_000)
        expect(useFlagForm.getState().draft.name).toBe("Saxony")
        expect(useFlagForm.getState().shown).toBe(true)
    })

    it("never reopens a different or already paid submission", async () => {
        const {start, from} = setup()
        useFlagSubmissions.setState({submissions: [opened, {...approved, id: "another"}]})
        start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        expect(useFlagForm.getState().shown).toBe(false)
    })

    it("honours a paid outcome on a cancelled route without offering checkout again", async () => {
        const {start, from, myCheckout} = setup()
        myCheckout.mockResolvedValue(paid)
        start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        expect(news()).toMatchObject({back: "paid"})
        expect(useFlagForm.getState().shown).toBe(false)
    })

    it("never reads a guest's checkout or restores an inaccessible order", async () => {
        const away = setup(guest)
        away.start()
        expect(away.myCheckout).not.toHaveBeenCalled()
        expect(news()).toMatchObject({back: "unconfirmed"})
        const {start, myCheckout, from} = setup()
        myCheckout.mockResolvedValue(undefined)
        start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(news()).toMatchObject({back: "unconfirmed"})
        expect(myCheckout).toHaveBeenCalledTimes(1)
        expect(useFlagForm.getState().shown).toBe(false)
    })

    it("drops a late reply after sign-out", async () => {
        const {start, myCheckout, sign} = setup()
        myCheckout.mockResolvedValue(paid)
        start()
        sign(guest)
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(news()).toMatchObject({back: "unconfirmed"})
        expect(myCheckout.mock.calls[0][1]?.aborted).toBe(true)
        expect(refresh).not.toHaveBeenCalled()
    })

    it("does not erase a newer departure when an earlier payment settles", async () => {
        const {start, myCheckout, storage} = setup()
        myCheckout.mockResolvedValue(paid)
        start()
        const newer = rememberDeparture("658236c7-c5f9-4eba-ad9f-6dddeed56612", storage)
        await vi.advanceTimersByTimeAsync(0)
        expect(visitFromShop(PAGE, storage)).toEqual(newer)
    })

    it("withdraws a previous offer to resume when the checkout can no longer be read", async () => {
        const {start, myCheckout, from} = setup()
        myCheckout.mockResolvedValueOnce(pending).mockResolvedValueOnce(undefined)
        start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        expect(useShop.getState().awaiting?.resume).toBeDefined()
        await vi.advanceTimersByTimeAsync(2_000)
        expect(useShop.getState().awaiting?.resume).toBeUndefined()
        expect(useShop.getState().awaiting?.state).toBe("unconfirmed")
    })

    it("backs off after network failure and never resets the deadline on refresh", async () => {
        const {start, storage, myCheckout} = setup()
        myCheckout.mockRejectedValue(new Error("offline"))
        const stop = start()
        await vi.advanceTimersByTimeAsync(5_999)
        expect(myCheckout).toHaveBeenCalledTimes(2)
        await vi.advanceTimersByTimeAsync(1)
        expect(myCheckout).toHaveBeenCalledTimes(3)
        stop()
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS - 6_001)
        expect(visitFromShop(new URL("?cosmeticOrder=abc&shop=paid", PAGE), storage)).toBeUndefined()
        const saved = visitFromShop(PAGE, storage)!
        expect(saved.until).toBe(Date.now() + 1)
        start(saved)
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(myCheckout).toHaveBeenCalledTimes(4)
        expect(news()).toMatchObject({back: "unconfirmed"})
        expect(visitFromShop(PAGE, storage)?.until).toBe(saved.until)
    })

    it("does not lose an unresolved checkout after two minutes or restart automatic checks on reload", async () => {
        const {start, myCheckout, storage, from} = setup()
        const stop = start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS + 5_000)
        stop()
        const old = visitFromShop(PAGE, storage)!
        expect(old.checkout).toBe(ID)
        useFlagForm.getState().close()
        const calls = myCheckout.mock.calls.length
        start(old)
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(myCheckout).toHaveBeenCalledTimes(calls + 1)
        expect(useFlagForm.getState().shown).toBe(false)
        expect(useShop.getState().awaiting?.resume).toEqual({id: ID, plan: "month"})
        expect(useShop.getState().awaiting?.check).toBeDefined()
    })

    it("resumes verification if sign-in completes by email in this tab, but never reads for the guest", async () => {
        const {start, myCheckout, sign} = setup(guest)
        myCheckout.mockResolvedValue(paid)
        start()
        await vi.advanceTimersByTimeAsync(1_000)
        expect(myCheckout).not.toHaveBeenCalled()
        sign(player)
        await vi.advanceTimersByTimeAsync(0)
        expect(news()).toMatchObject({back: "paid"})
        expect(myCheckout).toHaveBeenCalledTimes(1)
    })

    it("can check provider expiry immediately during backoff, with only one read in flight", async () => {
        const {start, myCheckout, from, storage} = setup()
        let finish!: (value: Checkout) => void
        myCheckout.mockResolvedValueOnce(pending).mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
        const stop = start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        const outstanding = useShop.getState().awaiting!
        expect(outstanding.id).toBe(ID)
        outstanding.check!()
        outstanding.check!()
        await vi.advanceTimersByTimeAsync(3_000)
        expect(myCheckout).toHaveBeenCalledTimes(2)
        expect(useShop.getState().awaiting?.check).toBeUndefined()
        finish({...pending, state: "expired"})
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(myCheckout).toHaveBeenCalledTimes(2)
        expect(news()).toMatchObject({back: "expired"})
        expect(useShop.getState().awaiting).toBeUndefined()
        expect(visitFromShop(PAGE, storage)).toBeUndefined()
        stop()
    })

    it.each(["pending", "expired", "paid"] as const)("ignores an earlier %s after a replacement, including the old deadline", async state => {
        const {start, myCheckout, from} = setup()
        let finish!: (value: Checkout) => void
        myCheckout.mockResolvedValueOnce(pending).mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
        const stop = start(from("cancelled"))
        await vi.advanceTimersByTimeAsync(0)
        const oldCheck = useShop.getState().awaiting!.check!
        await vi.advanceTimersByTimeAsync(2_000)
        const replacement = {id: "replacement", target: pending.target, state: "pending" as const, check: vi.fn(),
            resume: {id: "replacement", plan: "week" as const}}
        useShop.setState({awaiting: replacement})
        expect(myCheckout.mock.calls[1][1]?.aborted).toBe(true)
        finish({...pending, state})
        oldCheck()
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(myCheckout).toHaveBeenCalledTimes(2)
        expect(useShop.getState().awaiting).toBe(replacement)
        expect(useFlagForm.getState().shown).toBe(true)
        expect(news()).toMatchObject({back: "pending"})
        expect(refresh).not.toHaveBeenCalled()
        stop()
    })

    it("keeps polling for a profile update but ignores a late answer after a linked buyer switch", async () => {
        const {start, myCheckout, sign} = setup()
        myCheckout.mockResolvedValueOnce(pending).mockResolvedValueOnce(paid)
        const stop = start()
        sign({...player, accountId: "a"})
        await vi.advanceTimersByTimeAsync(0)
        expect(news()).toMatchObject({back: "pending"})
        sign({...player, accountId: "b"})
        expect(useShop.getState().awaiting).toBeUndefined()
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        expect(myCheckout).toHaveBeenCalledOnce()
        expect(refresh).not.toHaveBeenCalled()
        stop()
    })

    it("bounds a stalled manual check and allows another read, ignoring the late result", async () => {
        const {start, myCheckout} = setup()
        start()
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS)
        let answer!: (result: Checkout) => void
        myCheckout.mockImplementationOnce(() => new Promise((resolve) => { answer = resolve }))
        useShop.getState().awaiting?.check?.()
        expect(useShop.getState().awaiting?.check).toBeUndefined()
        await vi.advanceTimersByTimeAsync(10_000)
        expect(myCheckout.mock.calls.at(-1)?.[1]?.aborted).toBe(true)
        expect(useShop.getState().awaiting?.check).toBeDefined()
        answer(paid)
        await vi.advanceTimersByTimeAsync(0)
        expect(news()).toMatchObject({back: "pending"})
    })

    it("stops automatic checks and lets the buyer request a fresh read without starting another checkout", async () => {
        const {start, myCheckout} = setup()
        start()
        await vi.advanceTimersByTimeAsync(PAID_READ_FOR_MS * 2)
        const calls = myCheckout.mock.calls.length
        expect(calls).toBeLessThan(14)
        expect(useShop.getState().awaiting?.check).toBeDefined()
        myCheckout.mockResolvedValue(paid)
        useShop.getState().awaiting?.check?.()
        await vi.advanceTimersByTimeAsync(0)
        expect(news()).toMatchObject({back: "paid"})
        expect(useShop.getState().awaiting).toBeUndefined()
        expect(myCheckout).toHaveBeenCalledTimes(calls + 1)
    })
})
