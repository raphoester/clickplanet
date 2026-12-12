// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {AccountBackend, Provider} from "../../backends/account.ts"
import {AppealRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import {Shop, ShopRefusedError} from "../../backends/shop.ts"
import {NameColor, PlayerBackend} from "../../backends/player.ts"
import {ProgressionBackend} from "../../backends/progression.ts"
import {Submission} from "../../domain/flagSubmissions.ts"
import {FlagCatalog} from "../../domain/flags.ts"
import type {PlanPrice} from "../../domain/shop.ts"
import {useShop} from "../shop/shopStore.ts"
import {useMoveOffer} from "../moveOffer/moveOfferStore.ts"
import {COMPACT} from "../compact.ts"
import {AccountStore} from "../account/accountStore.ts"
import {useFlagForm} from "./flagFormStore.ts"
import {useFlags} from "./flagsStore.ts"
import FlagSubmissionEntry from "./FlagSubmissionEntry.tsx"
import FlagSubmissionPlace from "./FlagSubmissionPlace.tsx"
import {FlagShooter} from "./mapShot.ts"
import {useFlagSubmissions} from "./submissionsStore.ts"

const PIN = {latitude: 48.1, longitude: 11.6}

const submission = (changes: Partial<Submission> = {}): Submission => ({
    id: "s-1", name: "Bavaria", pin: PIN, flag: "", state: "waiting", submittedAt: 1, decidedAt: 1, paid: false, ...changes,
})

async function accountOf(linked: Provider[]) {
    const backend = {
        signInOptions: vi.fn(async (): Promise<Provider[]> => ["google", "discord"]),
        me: vi.fn(async () => ({linked})),
        startSignIn: vi.fn(async () => "https://accounts.example/authorize"),
        completeSignIn: vi.fn(async () => "signedIn" as const),
        startEmailSignIn: vi.fn(async () => undefined),
        completeEmailSignIn: vi.fn(async () => "signedIn" as const),
        signOut: vi.fn(async () => undefined),
        signOutEverywhere: vi.fn(async () => undefined),
        deleteAccount: vi.fn(async () => undefined),
    } satisfies AccountBackend
    const player = {
        profile: vi.fn(async () => ({accountId: "account-1", name: "Nova", color: NameColor.UNSPECIFIED})),
        setName: vi.fn(async (name: string) => ({accountId: "account-1", name})),
        setColor: vi.fn(async (color: NameColor) => color),
        setLanguage: vi.fn(async () => undefined),
    } satisfies PlayerBackend
    const progression = {
        titles: vi.fn(async () => ({wearable: [], tracks: []})),
        takesByCountry: vi.fn(async () => ({playsFor: [], playsAgainst: []})),
        wearTitle: vi.fn(async () => undefined),
    } satisfies ProgressionBackend
    const store = new AccountStore(backend, player, progression, {token: vi.fn(), held: vi.fn(), identity: vi.fn(), heldIdentity: vi.fn(), invalidate: vi.fn()},
        {navigate: vi.fn(), remember: vi.fn(), claimFlag: vi.fn(), language: {language: "en", picked: false}, optOutOfEmails: vi.fn(async () => {})})
    await store.load()
    return store
}

// The globe is in no test: its shot never comes.
const NEVER_SHOT: FlagShooter = () => new Promise(() => {})

const submitter = (changes: Partial<FlagSubmitter> = {}): FlagSubmitter => ({
    uploadPicture: vi.fn(), submitFlag: vi.fn(), myFlags: vi.fn(async () => ({submissions: [], held: [], credits: []})),
    appealSubmission: vi.fn(), setAnthem: vi.fn(), useCredit: vi.fn(), ...changes,
})

const shop = (changes: Partial<Shop> = {}): Shop => ({
    catalog: vi.fn(async () => ({plans: []})),
    checkout: vi.fn(async () => ({url: "https://checkout.stripe.com/c/pay/cs_1"})),
    myCheckout: vi.fn(),
    myRenewals: vi.fn(async () => []),
    stopRenewal: vi.fn(),
    ...changes,
})

const PLANS: PlanPrice[] = [
    {plan: "week", amount: 400, currency: "eur", renews: false},
    {plan: "month", amount: 1000, currency: "eur", renews: true},
    {plan: "year", amount: 6000, currency: "eur", renews: true},
]

const FLAG = "r-k3p9x2ma0b"
const PICTURE = {url: "https://media.clickplanet.lol/flags/pictures/ab.png", width: 768, height: 512, stretch: false, focusX: 0.5, focusY: 0.5}

const png = () => new File(["png"], "bavaria.png", {type: "image/png"})

// The store as a read answered it.
function read(submissions: Submission[], held: {code: string}[] = []) {
    useFlagSubmissions.setState({submissions, held, read: true})
}

beforeEach(() => {
    URL.createObjectURL = vi.fn(() => "blob:preview")
    URL.revokeObjectURL = vi.fn()
})

afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    useFlagSubmissions.getState().serve(undefined)
    useFlagSubmissions.setState({who: "nobody"})
    useShop.setState(useShop.getInitialState(), true)
    useMoveOffer.getState().serve(undefined)
    useFlags.setState(useFlags.getInitialState(), true)
    useFlags.setState({catalog: FlagCatalog.BUILT_IN})
    vi.restoreAllMocks()
})

describe("FlagSubmissionEntry", () => {
    it("shows nobody it, and a guest or a player the way to its region's flag, whatever it sent", () => {
        const view = render(<FlagSubmissionEntry/>)
        expect(screen.queryByRole("button")).toBeNull()

        act(() => useFlagSubmissions.setState({who: "guest"}))
        expect(screen.getByRole("button").textContent).toBe("Add your region's flag")

        act(() => {
            useFlagSubmissions.setState({who: "player"})
            read([submission({state: "opened", flag: FLAG})])
        })
        expect(screen.getByRole("button").textContent).toBe("Add your region's flag")
        expect(screen.getByRole("button").className).toContain("shop-shine")

        fireEvent.click(screen.getByRole("button"))
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "make"}, draft: {name: ""}})
        view.unmount()
    })

    it("offers the claim of a flag whose time ended that the picker's search finds", () => {
        useFlagSubmissions.setState({who: "player"})
        read([])
        useFlags.setState({catalog: FlagCatalog.BUILT_IN.withFlags([
            {code: FLAG, name: "Bavaria", closed: true, sold: {picture: PICTURE, endsAt: 1, closedAt: 1}},
            {code: "r-0a1b2c3d4e", name: "Bavarian Forest", closed: true, sold: {picture: PICTURE, endsAt: 1, closedAt: 1, removed: true}},
        ])})
        render(<FlagSubmissionEntry search="bava" unmatched/>)
        expect(screen.getByRole("button").textContent).toBe("Bavaria is available to claim.")
        cleanup()
        render(<FlagSubmissionEntry search="bava"/>)

        expect(screen.getByRole("button").textContent).toBe("Bavaria is available to claim.")
        fireEvent.click(screen.getByRole("button"))
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "flag", flag: FLAG, fromHub: false}})
        useFlags.setState({catalog: FlagCatalog.BUILT_IN})
    })

    it("names the flag as the picker's search typed it", () => {
        useFlagSubmissions.setState({who: "player"})
        read([])
        render(<FlagSubmissionEntry search=" Bavaria" unmatched/>)

        expect(screen.getByRole("button").textContent).toBe("Put “Bavaria” on the map")
        fireEvent.click(screen.getByRole("button"))
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "make"}, draft: {name: "Bavaria"}})
    })
})

describe("FlagSubmissionPlace", () => {
    const place = (account: AccountStore, sells: Shop = shop(), toCheckout = vi.fn()) =>
        render(<FlagSubmissionPlace account={account} submitter={submitter()} shooter={NEVER_SHOT} shop={sells} toCheckout={toCheckout}/>)

    it("shows a guest the region's flag and the sign-in buttons, never the form", async () => {
        const account = await accountOf([])
        useFlagForm.getState().open()
        place(account)

        expect(screen.getByRole("dialog", {name: "Add your region's flag"})).not.toBeNull()
        expect(screen.getByText("Put your region on the map")).not.toBeNull()
        expect(screen.getByText("Sign in to add your flag.")).not.toBeNull()
        expect(screen.getByRole("button", {name: "Sign in with Google"})).not.toBeNull()
        expect(screen.queryByRole("textbox")).toBeNull()
    })

    it("opens a door on a new flag for an account with none on its way: none, rejected or founded", async () => {
        const account = await accountOf(["google"])
        for (const submissions of [[], [submission({state: "rejected"})], [submission({state: "opened", flag: FLAG})]]) {
            read(submissions)
            useFlagForm.getState().open()
            const view = place(account)
            expect(screen.getByRole("dialog", {name: "Add your region's flag"})).not.toBeNull()
            expect(screen.getByRole("textbox", {name: "Name"})).not.toBeNull()
            view.unmount()
        }
    })

    it("opens the picker's doors on a new flag, beside the ones that wait, replacing none", async () => {
        const account = await accountOf(["google"])
        for (const sent of [submission(), submission({state: "approved"}), submission({paid: true})]) {
            read([sent])
            useFlagForm.getState().open("Swabia")
            const again = place(account)
            expect(screen.getByRole("dialog", {name: "Add your region's flag"})).not.toBeNull()
            expect(useFlagForm.getState().draft).toEqual({name: "Swabia"})
            again.unmount()
        }
    })

    it("opens the shop's door on the account's flags, or on a new flag when it has none", async () => {
        const account = await accountOf(["google"])
        read([])
        useFlagForm.getState().openShop()
        const view = place(account)
        expect(screen.getByRole("dialog", {name: "Add your region's flag"})).not.toBeNull()
        view.unmount()

        read([submission({state: "approved"})])
        useShop.setState({plans: PLANS})
        useFlagForm.getState().openShop()
        place(account)
        const user = userEvent.setup()
        expect(screen.getByRole("dialog", {name: "Your flags"})).not.toBeNull()
        expect(screen.getByText("Bavaria")).not.toBeNull()

        await user.click(screen.getByRole("button", {name: "Add a new flag"}))
        expect(screen.getByRole("dialog", {name: "Add your region's flag"})).not.toBeNull()
        expect(screen.queryByText(/This replaces/)).toBeNull()
    })

    it("opens a mail's flag on its pay page once the submissions are read, and the account's flags for another", async () => {
        const account = await accountOf(["google"])
        useShop.setState({plans: PLANS})
        useFlagSubmissions.setState({submissions: [], read: false})
        useFlagForm.getState().openMail({kind: "submission", id: "s-2"})
        const view = place(account)
        expect(screen.getByRole("status").textContent).toBe("Loading…")

        act(() => read([submission({id: "s-2", name: "Kurdistan", state: "approved"}), submission({state: "approved"})]))
        expect(screen.getByRole("dialog", {name: "Your flag"})).not.toBeNull()
        expect(screen.getByText("Kurdistan")).not.toBeNull()
        expect(screen.queryByText("Bavaria")).toBeNull()
        view.unmount()

        useFlagForm.getState().openMail({kind: "submission", id: "s-9"})
        const another = place(account)
        expect(screen.getByRole("dialog", {name: "Your flags"}), "a flag this account did not send: its own").not.toBeNull()
        another.unmount()

        useFlagForm.getState().openMail({kind: "flags"})
        place(account)
        expect(screen.getByRole("dialog", {name: "Your flags"})).not.toBeNull()
    })

    it("shows a guest the sign-in buttons before a mail's flag", async () => {
        const account = await accountOf([])
        useFlagForm.getState().openMail({kind: "submission", id: "s-2"})
        place(account)

        expect(screen.getByText("Sign in to add your flag.")).not.toBeNull()
        expect(screen.getByRole("button", {name: /Google/})).not.toBeNull()
    })

    it("waits for the account's submissions before it opens a door's step", async () => {
        const account = await accountOf(["google"])
        useFlagSubmissions.setState({submissions: [], read: false})
        useFlagForm.getState().open("Bavaria")
        place(account)
        expect(screen.getByRole("status").textContent).toBe("Loading…")

        act(() => read([]))
        expect((screen.getByRole("textbox", {name: "Name"}) as HTMLInputElement).value).toBe("Bavaria")
    })

    it("puts the form aside while the pin is aimed, and brings it back as it was on Escape or with the pin", async () => {
        const account = await accountOf(["google"])
        read([])
        useFlagForm.getState().compose({name: "Bavaria"})
        place(account)
        const user = userEvent.setup()

        await user.click(screen.getByRole("button", {name: "Put the capital on the globe"}))
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(screen.getByText("Tap your region's capital")).not.toBeNull()

        await user.keyboard("{Escape}")
        expect((screen.getByRole("textbox", {name: "Name"}) as HTMLInputElement).value).toBe("Bavaria")

        await user.click(screen.getByRole("button", {name: "Put the capital on the globe"}))
        act(() => useFlagForm.getState().pinned({pin: PIN, place: "Upper Bavaria"}))
        expect(screen.getByText("Capital")).not.toBeNull()
        expect(screen.getAllByText("Upper Bavaria")).toHaveLength(2)
        expect(screen.getByText("48.10° N, 11.60° E")).not.toBeNull()
    })
})

describe("the paywall", () => {
    const typed = {name: "Bavaria", file: png(), pinned: {pin: PIN, place: "Upper Bavaria"}}

    async function paywall(sent: Submission, sells: Shop = shop(), toCheckout = vi.fn(), sends: FlagSubmitter = submitter()) {
        const account = await accountOf(["google"])
        read([sent])
        useShop.setState({plans: PLANS})
        useFlagForm.setState({draft: typed})
        useFlagForm.getState().showPaywall(sent, typed)
        return render(<FlagSubmissionPlace account={account} submitter={sends} shooter={NEVER_SHOT} shop={sells} toCheckout={toCheckout}/>)
    }

    it("shows the current move allowance before payment and removes it when the offer ends", async () => {
        useMoveOffer.getState().receive({state: "used", seasonId: "active", tiles: 8})
        await paywall(submission())
        const summary = screen.getByText("Move used this season").closest("summary")!
        expect(summary.closest("details")?.open).toBe(false)
        fireEvent.click(summary)
        expect(summary.closest("details")?.open).toBe(true)
        expect(screen.getByText(/Buying a flag never adds a move/)).toBeTruthy()
        act(() => read([submission({paid: true})]))
        expect(screen.queryByText(/Buying a flag never adds a move/)).toBeNull()
    })

    it("keeps one price and Pay action in the compact footer while terms and consent scroll", async () => {
        vi.stubGlobal("matchMedia", (query: string) => ({matches: query === COMPACT}))
        const sells = shop()
        await paywall(submission(), sells)
        const pay = screen.getByRole("button", {name: "Pay €4"}) as HTMLButtonElement
        const consent = screen.getByRole("checkbox")
        expect(pay.closest(".modal-footer")).toBeTruthy()
        expect(consent.closest(".modal-body")).toBeTruthy()
        expect(pay.disabled).toBe(true)
        fireEvent.click(screen.getByRole("radio", {name: /1 month/}))
        expect(screen.getByRole("button", {name: "Pay €10"})).toBe(pay)
        expect(pay.disabled).toBe(true)
        fireEvent.click(consent)
        expect(pay.disabled).toBe(false)
        fireEvent.click(pay)
        expect(sells.checkout).toHaveBeenCalledOnce()
    })

    it("shows the flag made, the plans once, and pays before the verdict", async () => {
        const sells = shop()
        const toCheckout = vi.fn()
        await paywall(submission(), sells, toCheckout)
        const user = userEvent.setup()

        expect(document.querySelector(".flag-card")?.textContent).toBe("BavariaUpper BavariaWaiting")
        expect(document.querySelector(".flag-card img")?.getAttribute("src")).toBe("blob:preview")
        expect(screen.getByRole("status").textContent).toBe("Your flag goes live once approved and paid for.")
        expect(screen.getAllByRole("radiogroup")).toHaveLength(1)
        expect(screen.getByRole("radio", {name: /1 week/}).getAttribute("aria-checked")).toBe("true")
        await user.click(screen.getByRole("checkbox"))
        await user.click(screen.getByRole("button", {name: "Pay €4"}))

        expect(sells.checkout).toHaveBeenCalledWith({plan: "week", target: {kind: "submission", id: "s-1"}, startsNow: true})
        expect(toCheckout).toHaveBeenCalledWith("https://checkout.stripe.com/c/pay/cs_1")
    })

    it("goes back to the flag while it waits, as a change of it", async () => {
        await paywall(submission())

        await userEvent.setup().click(screen.getByRole("button", {name: "Back"}))

        expect(screen.getByRole("dialog", {name: "Change your flag"})).not.toBeNull()
        expect(useFlagForm.getState().draft).toEqual({...typed, replaces: "s-1"})
    })

    it("shows an approval as it comes, which no Back changes, and keeps the plan and the consent", async () => {
        const sells = shop()
        useShop.getState().choose("year")
        await paywall(submission(), sells)
        const user = userEvent.setup()
        await user.click(screen.getByRole("checkbox"))

        act(() => read([submission({state: "approved", picture: PICTURE})]))

        expect(document.querySelector(".flag-card")?.textContent).toBe("BavariaUpper BavariaApproved")
        expect(document.querySelector(".flag-card img")?.getAttribute("src")).toBe(PICTURE.url)
        expect(screen.getByRole("status").textContent).toBe("Approved! Pick a plan to open it.")
        expect(screen.queryByRole("button", {name: "Back"})).toBeNull()
        await user.click(screen.getByRole("button", {name: "Pay €60"}))
        expect(sells.checkout).toHaveBeenCalledWith({plan: "year", target: {kind: "submission", id: "s-1"}, startsNow: true})
    })

    it("shows a rejection before any payment, and fixes it from what was typed as a new flag", async () => {
        await paywall(submission())

        act(() => read([submission({state: "rejected", rejection: {reason: "not-a-place", note: "A club's crest."}})]))

        expect(screen.getByText("Rejected")).not.toBeNull()
        expect(screen.getByRole("status").textContent).toBe("It is not the flag of a place.")
        expect(screen.getByText("A club's crest.")).not.toBeNull()
        expect(screen.queryByRole("button", {name: "Ask a person to look again"}), "the operator's: final").toBeNull()
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByRole("button", {name: /^Pay/})).toBeNull()

        await userEvent.setup().click(screen.getByRole("button", {name: "Fix it"}))

        expect(screen.getByRole("dialog", {name: "Add your region's flag"})).not.toBeNull()
        expect(useFlagForm.getState().draft).toEqual(typed)
    })

    it("asks a person to look again at the judge's rejection, once, and the flag waits for the team", async () => {
        const rejected = submission({state: "rejected", rejection: {reason: "not-a-place", note: "A cartoon."}, rejectedByJudge: true})
        const appealSubmission = vi.fn(async () => submission({appealed: true, decidedAt: 2}))
        await paywall(rejected, shop(), vi.fn(), submitter({appealSubmission}))

        await userEvent.setup().click(screen.getByRole("button", {name: "Ask a person to look again"}))

        expect(appealSubmission).toHaveBeenCalledWith("s-1")
        expect(screen.getByRole("status").textContent).toBe("A person is looking at it again.")
        expect(screen.queryByRole("button", {name: "Ask a person to look again"})).toBeNull()
        expect(screen.queryByRole("radio"), "paid once approved").toBeNull()
        expect(screen.queryByRole("button", {name: "Back"}), "not changed while a person looks").toBeNull()
    })

    it("says why a person can't look again", async () => {
        const rejected = submission({state: "rejected", rejection: {reason: "exists", note: ""}, rejectedByJudge: true})
        const appealSubmission = vi.fn(async () => {
            throw new AppealRefusedError("refused")
        })
        await paywall(rejected, shop(), vi.fn(), submitter({appealSubmission}))

        await userEvent.setup().click(screen.getByRole("button", {name: "Ask a person to look again"}))

        expect(screen.getByRole("alert").textContent).toBe("A person can't look at this flag again.")
        expect(screen.getByRole("button", {name: "Ask a person to look again"})).not.toBeNull()
    })

    it("fixes a rejection found by a door from what was sent, the picture picked again", async () => {
        const account = await accountOf(["google"])
        read([submission({state: "approved"})])
        useFlagForm.getState().showPaywall(submission({state: "approved"}))
        render(<FlagSubmissionPlace account={account} submitter={submitter()} shooter={NEVER_SHOT} shop={shop()} toCheckout={vi.fn()}/>)

        act(() => read([submission({state: "rejected", rejection: {reason: "other", note: ""}})]))
        await userEvent.setup().click(screen.getByRole("button", {name: "Fix it"}))

        expect(useFlagForm.getState().draft).toEqual({name: "Bavaria", pinned: {pin: PIN}})
    })

    it("offers nothing more and no change for a flag paid, while it is checked and as it opens", async () => {
        await paywall(submission({paid: true}))

        expect(screen.getByRole("status").textContent).toBe("Payment received. Your flag will open if approved.")
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByRole("button", {name: "Back"})).toBeNull()

        act(() => read([submission({state: "approved", paid: true, picture: PICTURE})]))
        expect(screen.getByRole("status").textContent).toBe("Approved! It opens now.")
        expect(screen.queryByRole("radio")).toBeNull()

        act(() => read([submission({state: "opened", flag: FLAG, picture: PICTURE})]))
        expect(screen.getByRole("status").textContent).toBe("Bavaria is in the game!")
    })

    it("offers no plan while the shop is off, and goes back to a flag that waits", async () => {
        await paywall(submission({submittedAt: Date.UTC(2026, 10, 24, 12)}))
        act(() => useShop.setState({plans: []}))

        expect(screen.getByRole("status").textContent).toBe("Sent on Nov 24, 2026.")
        expect(screen.queryByRole("radio")).toBeNull()
        expect(document.querySelector(".modal-footer")?.textContent).toBe("Back")

        act(() => read([submission({state: "approved"})]))
        expect(screen.getByRole("status").textContent).toBe("Approved! It opens soon.")
        expect(document.querySelector(".modal-footer")).toBeNull()
    })

    it("sells nothing for a flag whose name another flag took, and sends it under another name as a new flag", async () => {
        const sells = shop()
        await paywall(submission(), sells)
        const user = userEvent.setup()

        act(() => read([submission({state: "approved", picture: PICTURE, nameTaken: true})]))

        expect(screen.getByRole("status").textContent).toBe("Another flag took this name.")
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByRole("button", {name: /^Pay/})).toBeNull()
        expect(document.querySelector(".modal-footer")?.textContent).toBe("Send it under another name")

        await user.click(screen.getByRole("button", {name: "Send it under another name"}))

        expect(screen.getByRole("dialog", {name: "Add your region's flag"}), "approved: a new flag, beside it").not.toBeNull()
        expect(useFlagForm.getState().draft).toEqual({...typed, taken: "Bavaria"})
        expect(screen.getByRole("status").textContent).toBe("Another flag took this name. Give yours another one.")
        expect(screen.getByRole("button", {name: "Next"})).toHaveProperty("disabled", true)
        expect(screen.queryByText("Pick your flag's picture again: the game keeps no copy of it."), "the picture typed").toBeNull()

        await user.clear(screen.getByLabelText("Name"))
        await user.type(screen.getByLabelText("Name"), "bavaria")
        expect(screen.getByRole("button", {name: "Next"}), "whatever its case").toHaveProperty("disabled", true)
        await user.type(screen.getByLabelText("Name"), " 1806")

        expect(screen.queryByText("Another flag took this name. Give yours another one.")).toBeNull()
        expect(screen.getByRole("button", {name: "Next"})).toHaveProperty("disabled", false)
        expect(sells.checkout).not.toHaveBeenCalled()
    })

    it("sends a flag that waits whose name another flag took again as a change of it, the picture picked again", async () => {
        const account = await accountOf(["google"])
        const taken = submission({nameTaken: true})
        read([taken])
        useShop.setState({plans: PLANS})
        useFlagForm.getState().showPaywall(taken)
        render(<FlagSubmissionPlace account={account} submitter={submitter()} shooter={NEVER_SHOT} shop={shop()} toCheckout={vi.fn()}/>)

        expect(screen.getByRole("status").textContent).toBe("Another flag took this name.")
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByRole("button", {name: "Back"}), "one way out").toBeNull()

        await userEvent.setup().click(screen.getByRole("button", {name: "Send it under another name"}))

        expect(screen.getByRole("dialog", {name: "Change your flag"})).not.toBeNull()
        expect(useFlagForm.getState().draft).toEqual({name: "Bavaria", pinned: {pin: PIN}, taken: "Bavaria", replaces: "s-1"})
        expect(screen.getByText("Pick your flag's picture again: the game keeps no copy of it.")).not.toBeNull()
    })

    it("reads the flag again when the shop refuses its checkout, and says another flag took its name", async () => {
        const approved = submission({state: "approved", picture: PICTURE})
        // Another player's Bavaria opens while the paywall shows.
        let nameTaken = false
        const sends = submitter({myFlags: vi.fn(async () => ({submissions: [{...approved, nameTaken}], held: [], credits: []}))})
        const checkout = vi.fn(async () => {
            nameTaken = true
            throw new ShopRefusedError("unavailable")
        })
        useFlagSubmissions.getState().serve(sends)
        await paywall(approved, shop({checkout}), vi.fn(), sends)
        const user = userEvent.setup()

        await user.click(screen.getByRole("checkbox"))
        await user.click(screen.getByRole("button", {name: "Pay €4"}))

        expect(checkout).toHaveBeenCalledOnce()
        await vi.waitFor(() => expect(screen.getByRole("status").textContent).toBe("Another flag took this name."))
        expect(screen.queryByRole("button", {name: /^Pay/})).toBeNull()
        expect(screen.queryByRole("alert"), "no refusal left on a plan that is gone").toBeNull()
    })

    it("shows the flag as sent while no read lists it yet", async () => {
        await paywall(submission({id: "s-2", name: "Swabia"}))
        act(() => read([]))

        expect(document.querySelector(".flag-card-name")?.textContent).toBe("Swabia")
    })
})
