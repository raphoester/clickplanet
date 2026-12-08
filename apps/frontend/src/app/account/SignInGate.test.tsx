// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import {StrictMode} from "react"
import {FakeAccountBackend} from "../../backends/fakeAccountBackend.ts"
import {NoSession} from "../../backends/session.ts"
import {AccountStore} from "./accountStore.ts"
import {rememberSignIn} from "./rememberedSignIn.ts"
import SignInGate from "./SignInGate.tsx"

const code = {kind: "code" as const, code: "abc", state: "xyz"}

function setup() {
    const accountBackend = new FakeAccountBackend()
    const optOutOfEmails = vi.fn(async () => {})
    const account = new AccountStore(accountBackend, accountBackend, accountBackend, new NoSession(), {navigate: vi.fn(), remember: rememberSignIn, claimFlag: vi.fn(), language: {language: "en", picked: false}, optOutOfEmails})
    const completeSignIn = vi.spyOn(accountBackend, "completeSignIn")

    render(<StrictMode>
        <SignInGate callback={code} account={account}>
            <p>the game</p>
        </SignInGate>
    </StrictMode>)

    return {completeSignIn, account, optOutOfEmails}
}

beforeEach(() => window.sessionStorage.clear())
afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
})

describe("SignInGate", () => {
    it("trades the code once, as a sign-in, and swaps the game in", async () => {
        rememberSignIn("discord", "signIn", true)

        const {completeSignIn} = setup()

        expect(await screen.findByText("the game")).toBeDefined()
        expect(completeSignIn).toHaveBeenCalledTimes(1)
        expect(completeSignIn).toHaveBeenCalledWith("abc", "xyz")
    })

    it("tells the account the sign-in was Discord's, which joins the server a moment later", async () => {
        rememberSignIn("discord", "link", true)

        const {account} = setup()

        expect(await screen.findByText("the game")).toBeDefined()
        expect(account.state()).toMatchObject({kind: "ready", joiningDiscord: true})
    })

    it("tells no other provider's sign-in as Discord's", async () => {
        rememberSignIn("google", "signIn", true)

        const {account} = setup()

        expect(await screen.findByText("the game")).toBeDefined()
        expect(account.state()).not.toHaveProperty("joiningDiscord")
    })

    it("says no to the marketing emails once the sign-in lands, when the box was unticked before the redirect", async () => {
        rememberSignIn("google", "signIn", false)

        const {optOutOfEmails} = setup()

        expect(await screen.findByText("the game")).toBeDefined()
        expect(optOutOfEmails).toHaveBeenCalledTimes(1)
    })

    it("writes nothing when the box was left ticked", async () => {
        rememberSignIn("google", "signIn", false)
        rememberSignIn("google", "signIn", true)

        const {optOutOfEmails} = setup()

        expect(await screen.findByText("the game")).toBeDefined()
        expect(optOutOfEmails).not.toHaveBeenCalled()
    })
})
