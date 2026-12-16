// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {TIKTOK_PROFILE, YOUTUBE_CHANNEL} from "../../links.ts"
import AskNudge from "./AskNudge.tsx"

afterEach(() => {
    cleanup()
})

function tiktok() {
    const onOpen = vi.fn()
    const onClose = vi.fn()
    render(<AskNudge ask="tiktok" onOpen={onOpen} onClose={onClose}/>)
    return {onOpen, onClose}
}

describe("AskNudge", () => {
    it("asks for a follow in a modal dialog, labelled by its title, over the whole screen", () => {
        tiktok()

        const dialog = screen.getByRole("dialog", {name: "ClickPlanet on TikTok"})
        expect(dialog.getAttribute("aria-modal")).toBe("true")
        expect(document.querySelector(".modal")).not.toBeNull()
    })

    it("closes on the close button, on Escape and on the backdrop, but not on the panel", async () => {
        const user = userEvent.setup()
        const {onClose} = tiktok()

        await user.click(screen.getByText("The biggest wars of the day, in short videos."))
        expect(onClose).not.toHaveBeenCalled()

        await user.click(screen.getByRole("button", {name: "Close"}))
        await user.keyboard("{Escape}")
        await user.click(document.querySelector(".modal")!)
        expect(onClose).toHaveBeenCalledTimes(3)
    })

    it("keeps the focus inside the dialog, and hands it back once closed", async () => {
        const user = userEvent.setup()
        const opener = document.createElement("button")
        opener.textContent = "opener"
        document.body.appendChild(opener)
        opener.focus()

        const {unmount} = render(<AskNudge ask="tiktok" onOpen={vi.fn()} onClose={vi.fn()}/>)
        const panel = document.querySelector(".modal-content")!
        expect(panel.contains(document.activeElement)).toBe(true)
        for (let i = 0; i < 6; i++) {
            await user.tab()
            expect(panel.contains(document.activeElement)).toBe(true)
        }
        await user.tab({shift: true})
        expect(panel.contains(document.activeElement)).toBe(true)

        unmount()
        expect(document.activeElement).toBe(opener)
        opener.remove()
    })

    it("tells that the follow's link was opened", async () => {
        const {onOpen, onClose} = tiktok()

        const follow = screen.getByRole("link", {name: "Follow @clickplanetlol"})
        expect(follow.getAttribute("href")).toBe(TIKTOK_PROFILE)
        await userEvent.setup().click(follow)

        expect(onOpen).toHaveBeenCalledOnce()
        expect(onClose).not.toHaveBeenCalled()
    })

    it("asks for a subscribe on YouTube, with its link", () => {
        render(<AskNudge ask="youtube" onOpen={vi.fn()} onClose={vi.fn()}/>)

        expect(screen.getByRole("dialog", {name: "ClickPlanet on YouTube"})).toBeDefined()
        expect(screen.getByRole("link", {name: "Subscribe"}).getAttribute("href")).toBe(YOUTUBE_CHANNEL)
    })
})
