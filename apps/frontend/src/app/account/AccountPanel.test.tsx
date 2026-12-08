// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {useSyncExternalStore} from "react"
import {AccountBackend, Me, Provider} from "../../backends/account.ts"
import {ColoredProfile, NameColor, PlayerBackend, Profile, RenameTooSoonError} from "../../backends/player.ts"
import {ProgressionBackend} from "../../backends/progression.ts"
import {FakeClipsBackend} from "../../backends/fakeClipsBackend.ts"
import {FakeEmailsBackend} from "../../backends/fakeEmailsBackend.ts"
import {AccountStore} from "./accountStore.ts"
import AccountPanel from "./AccountPanel.tsx"

afterEach(cleanup)

const DAY_MS = 24 * 3600_000

async function signedIn(profile: ColoredProfile, setName: (name: string) => Promise<Profile>) {
    const backend = {
        signInOptions: vi.fn(async (): Promise<Provider[]> => ["google"]),
        me: vi.fn(async (): Promise<{linked: Provider[]}> => ({linked: ["google"]})),
        startSignIn: vi.fn(async () => "https://google.example/authorize"),
        completeSignIn: vi.fn(async () => "signedIn" as const),
        startEmailSignIn: vi.fn(async () => undefined),
        completeEmailSignIn: vi.fn(async () => "signedIn" as const),
        signOut: vi.fn(async () => undefined),
        signOutEverywhere: vi.fn(async () => undefined),
        deleteAccount: vi.fn(async () => undefined),
    } satisfies AccountBackend
    const player = {
        profile: vi.fn(async () => profile),
        setName: vi.fn(setName),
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
    await vi.waitFor(() => expect(store.state()).toMatchObject({username: profile.name}))

    const playerInfo = {playerInfo: async () => undefined}
    const clips = new FakeClipsBackend()
    const emails = new FakeEmailsBackend()

    function Panel() {
        const state = useSyncExternalStore(store.subscribe, store.state)
        return state.kind === "ready" ? <AccountPanel state={state} store={store} playerInfo={playerInfo} clips={clips} emails={emails} onDelete={vi.fn()}/> : null
    }

    render(<Panel/>)
    const user = userEvent.setup()
    await user.click(screen.getByRole("tab", {name: "Account"}))
    return {player, user}
}

describe("UsernameForm", () => {
    it("waits until the name may change again, and says when", async () => {
        await signedIn({accountId: "account-1", name: "Ana", color: NameColor.UNSPECIFIED, renamableAt: Date.now() + 10 * DAY_MS},
            async (name) => ({accountId: "account-1", name}))

        expect((screen.getByLabelText("Username") as HTMLInputElement).disabled).toBe(true)
        expect((screen.getByRole("button", {name: "Save"}) as HTMLButtonElement).disabled).toBe(true)
        expect(screen.getByText(/^You can change it on /)).toBeDefined()
    })

    it("is open again once that time has passed", async () => {
        await signedIn({accountId: "account-1", name: "Ana", color: NameColor.UNSPECIFIED, renamableAt: Date.now() - 1000},
            async (name) => ({accountId: "account-1", name}))

        expect((screen.getByLabelText("Username") as HTMLInputElement).disabled).toBe(false)
        expect(screen.queryByText(/^You can change it on /)).toBeNull()
    })

    it("says when a change refused as too soon is allowed, and waits for it", async () => {
        const {user} = await signedIn({accountId: "account-1", name: "Ana", color: NameColor.UNSPECIFIED}, async () => {
            throw new RenameTooSoonError(Date.now() + 5 * DAY_MS)
        })

        await user.clear(screen.getByLabelText("Username"))
        await user.type(screen.getByLabelText("Username"), "Bob")
        await user.click(screen.getByRole("button", {name: "Save"}))

        expect(await screen.findByText(/^You can change it on /)).toBeDefined()
        expect((screen.getByLabelText("Username") as HTMLInputElement).disabled).toBe(true)
        expect(screen.queryByRole("alert")).toBeNull()
    })
})

describe("AccountSettings", () => {
    it("lets a player signed in with a provider sign out", async () => {
        await signedIn({accountId: "account-1", name: "Ana", color: NameColor.UNSPECIFIED}, async (name) => ({accountId: "account-1", name}))

        expect(screen.getByRole("button", {name: "Sign out"})).toBeDefined()
        expect(screen.getByRole("button", {name: "Sign out everywhere"})).toBeDefined()
    })
})

// The panel as an account of these providers sees it, with or without an address: the emails' switch and the box.
async function panelOf(me: Me, emails = new FakeEmailsBackend()) {
    const backend = {
        signInOptions: vi.fn(async (): Promise<Provider[]> => ["google", "discord", "email"]),
        me: vi.fn(async () => me),
        startSignIn: vi.fn(async () => "https://google.example/authorize"),
        completeSignIn: vi.fn(async () => "signedIn" as const),
        startEmailSignIn: vi.fn(async () => undefined),
        completeEmailSignIn: vi.fn(async () => "signedIn" as const),
        signOut: vi.fn(async () => undefined),
        signOutEverywhere: vi.fn(async () => undefined),
        deleteAccount: vi.fn(async () => undefined),
    } satisfies AccountBackend
    const player = {
        profile: vi.fn(async () => ({accountId: "account-1", name: "Ana", color: NameColor.UNSPECIFIED})),
        setName: vi.fn(async (name: string) => ({accountId: "account-1", name})),
        setColor: vi.fn(async (color: NameColor) => color),
        setLanguage: vi.fn(async () => undefined),
    } satisfies PlayerBackend
    const progression = {
        titles: vi.fn(async () => ({wearable: [], tracks: []})),
        takesByCountry: vi.fn(async () => ({playsFor: [], playsAgainst: []})),
        wearTitle: vi.fn(async () => undefined),
    } satisfies ProgressionBackend
    const remember = vi.fn()
    const store = new AccountStore(backend, player, progression, {token: vi.fn(), held: vi.fn(), identity: vi.fn(), heldIdentity: vi.fn(), invalidate: vi.fn()},
        {navigate: vi.fn(), remember, claimFlag: vi.fn(), language: {language: "en", picked: false}, optOutOfEmails: vi.fn(async () => {})})
    await store.load()
    if (me.linked.length > 0) await vi.waitFor(() => expect(store.state()).toMatchObject({username: "Ana"}))

    function Panel() {
        const state = useSyncExternalStore(store.subscribe, store.state)
        return state.kind === "ready"
            ? <AccountPanel state={state} store={store} playerInfo={{playerInfo: async () => undefined}} clips={new FakeClipsBackend()}
                            emails={emails} onDelete={vi.fn()}/>
            : null
    }

    render(<Panel/>)
    const user = userEvent.setup()
    if (me.linked.length > 0) await user.click(screen.getByRole("tab", {name: "Account"}))
    return {user, remember, emails}
}

const marketingBox = () => screen.queryByRole("checkbox", {name: "Yes, I want to receive marketing updates"})

describe("the marketing emails", () => {
    it("a guest's sign-in buttons carry the box, ticked, and its choice goes with the provider pressed", async () => {
        const {user, remember} = await panelOf({linked: []})

        expect((marketingBox() as HTMLInputElement).checked).toBe(true)
        await user.click(marketingBox() as HTMLElement)
        await user.click(screen.getByRole("button", {name: "Sign in with Google"}))

        expect(remember).toHaveBeenCalledWith("google", "signIn", false)
        expect(screen.queryByRole("switch", {name: "Marketing emails"})).toBeNull()
    })

    it("an account that holds an address has the switch, and no box beside its links", async () => {
        const emails = new FakeEmailsBackend()
        const {user} = await panelOf({linked: ["google"], hasEmail: true}, emails)

        const toggle = await screen.findByRole("switch", {name: "Marketing emails"}) as HTMLInputElement
        expect(toggle.checked).toBe(true)
        expect(marketingBox()).toBeNull()

        await user.click(toggle)

        expect(await emails.emailsOn()).toBe(false)
    })

    it("an account with no address has no switch: nothing is written to it", async () => {
        await panelOf({linked: ["discord"], hasEmail: false})

        expect(await screen.findByRole("switch", {name: "Show my name in clips"})).toBeDefined()
        expect(screen.queryByRole("switch", {name: "Marketing emails"})).toBeNull()
    })
})
