// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {AccountBackend, Provider} from "../../backends/account.ts"
import {NameColor, PlayerBackend} from "../../backends/player.ts"
import {ProgressionBackend} from "../../backends/progression.ts"
import {AccountStore} from "./accountStore.ts"
import SignInPitchModal from "./SignInPitchModal.tsx"

afterEach(cleanup)

async function guest() {
    const backend = {
        signInOptions: vi.fn(async (): Promise<Provider[]> => ["google", "discord"]),
        me: vi.fn(async () => ({linked: []})),
        startSignIn: vi.fn(async () => "https://discord.example/authorize"),
        completeSignIn: vi.fn(async () => "signedIn" as const),
        startEmailSignIn: vi.fn(async () => undefined),
        completeEmailSignIn: vi.fn(async () => "signedIn" as const),
        signOut: vi.fn(async () => undefined),
        signOutEverywhere: vi.fn(async () => undefined),
        deleteAccount: vi.fn(async () => undefined),
    } satisfies AccountBackend
    const player = {
        profile: vi.fn(async () => ({accountId: "account-1", name: "", color: NameColor.UNSPECIFIED})),
        setName: vi.fn(async (name: string) => ({accountId: "account-1", name})),
        setColor: vi.fn(async (color: NameColor) => color),
        setLanguage: vi.fn(async () => undefined),
    } satisfies PlayerBackend
    const progression = {
        titles: vi.fn(async () => ({wearable: [], tracks: []})),
        takesByCountry: vi.fn(async () => ({playsFor: [], playsAgainst: []})),
        wearTitle: vi.fn(async () => undefined),
    } satisfies ProgressionBackend
    const navigate = vi.fn()
    const remember = vi.fn()
    const store = new AccountStore(backend, player, progression, {token: vi.fn(), held: vi.fn(), identity: vi.fn(), heldIdentity: vi.fn(), invalidate: vi.fn()}, {navigate, remember, claimFlag: vi.fn(), language: {language: "en", picked: false}, optOutOfEmails: vi.fn(async () => {})})

    await store.load()
    const state = store.state()
    if (state.kind !== "ready") throw new Error(`the store is ${state.kind}`)

    return {store, state, backend, navigate, remember}
}

describe("SignInPitchModal", () => {
    it("says what signing in is worth, and that nobody has to", async () => {
        const {store, state} = await guest()
        render(<SignInPitchModal state={state} store={store} multiplier={2} onClose={vi.fn()}/>)

        expect(screen.getByRole("dialog", {name: "Sign in and stand out"})).toBeDefined()
        expect(screen.getByText(/refill 2× as fast/)).toBeDefined()
        expect(screen.getByText("It is free. You do not need an account to play.")).toBeDefined()
    })

    it("sells more than speed: a name, a team chat, a color, a place on the board and a streak flame", async () => {
        const {store, state} = await guest()
        render(<SignInPitchModal state={state} store={store} multiplier={2} onClose={vi.fn()}/>)

        const perks = screen.getAllByRole("listitem").map((item) => item.querySelector("strong")?.textContent)
        expect(perks).toEqual([
            "Click 2× faster.",
            "Your name.",
            "Your team chat.",
            "Your color.",
            "Your place on the board.",
            "Your streak flame.",
        ])
    })

    it("signs in with the provider pressed", async () => {
        const {store, state, backend, navigate} = await guest()
        render(<SignInPitchModal state={state} store={store} multiplier={2} onClose={vi.fn()}/>)

        await userEvent.setup().click(screen.getByRole("button", {name: "Sign in with Discord"}))

        expect(backend.startSignIn).toHaveBeenCalledWith("discord", "signIn")
        expect(navigate).toHaveBeenCalledWith("https://discord.example/authorize")
    })

    it("carries the marketing box, ticked: the sign-in it goes with writes nothing", async () => {
        const {store, state, remember} = await guest()
        render(<SignInPitchModal state={state} store={store} multiplier={2} onClose={vi.fn()}/>)

        const box = screen.getByRole("checkbox", {name: "Yes, I want to receive marketing updates"}) as HTMLInputElement
        expect(box.checked).toBe(true)

        await userEvent.setup().click(screen.getByRole("button", {name: "Sign in with Google"}))

        expect(remember).toHaveBeenCalledWith("google", "signIn", true)
    })

    it("unticked, the sign-in remembers it across the provider's redirect", async () => {
        const {store, state, remember} = await guest()
        render(<SignInPitchModal state={state} store={store} multiplier={2} onClose={vi.fn()}/>)
        const user = userEvent.setup()

        await user.click(screen.getByRole("checkbox", {name: "Yes, I want to receive marketing updates"}))
        await user.click(screen.getByRole("button", {name: "Sign in with Discord"}))

        expect(remember).toHaveBeenCalledWith("discord", "signIn", false)
    })
})
