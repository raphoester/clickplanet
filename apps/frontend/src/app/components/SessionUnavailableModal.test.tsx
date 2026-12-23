// @vitest-environment jsdom
import {afterEach, expect, it} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {useRefusedClicks} from "../clicks/refusedClicksStore.ts"
import SessionUnavailableModal from "./SessionUnavailableModal.tsx"

afterEach(() => {
    cleanup()
    useRefusedClicks.setState(useRefusedClicks.getInitialState(), true)
})

it("shows browser troubleshooting when verification fails", () => {
    render(<SessionUnavailableModal/>)
    act(() => useRefusedClicks.getState().failSession("verification"))

    expect(screen.getByRole("dialog", {name: "Couldn't verify your browser"}).textContent)
        .toContain("challenges.cloudflare.com")
})

it.each([
    ["session", "Could not start a session. Try again in a moment."],
    ["rate-limited", "Too many tries from your network. Wait one minute, then try again."],
] as const)("gives retry advice for %s without blaming browser verification", async (reason, advice) => {
    const user = userEvent.setup()
    render(<SessionUnavailableModal/>)
    act(() => useRefusedClicks.getState().failSession(reason))

    const dialog = screen.getByRole("dialog", {name: "That click didn't go through"})
    expect(dialog.textContent).toContain(advice)
    expect(dialog.textContent).not.toContain("challenges.cloudflare.com")

    await user.click(screen.getByRole("button", {name: "Got it"}))
    expect(screen.queryByRole("dialog")).toBeNull()
})
