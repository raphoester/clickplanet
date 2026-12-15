// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {PlayerReport, SupportRejectedError, SupportReportedAlreadyError} from "../../backends/support.ts"
import ReportPlayerModal from "./ReportPlayerModal.tsx"

afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
})

function setup(reportPlayer: (report: PlayerReport) => Promise<void> = vi.fn(async () => undefined)) {
    const onClose = vi.fn()
    render(<ReportPlayerModal accountId="account-1" name="guest_a1b2c3" reporter={{reportPlayer}}
                              onClose={onClose}/>)
    return {reportPlayer, onClose, user: userEvent.setup()}
}

const reason = (name: string) => screen.getByRole("radio", {name}) as HTMLButtonElement
const send = () => screen.getByRole("button", {name: "Send"}) as HTMLButtonElement
const details = () => screen.getByRole("textbox", {name: "Details"}) as HTMLTextAreaElement

describe("ReportPlayerModal", () => {
    it("names the player, asks why first, and sends nothing before a reason is picked", () => {
        setup()

        expect(screen.getByRole("dialog", {name: "Report guest_a1b2c3"})).not.toBeNull()
        expect(screen.getAllByRole("radio").map((option) => option.textContent))
            .toEqual(["Cheating or a bot", "Abuse in the chat", "Offensive name", "Something else"])
        expect(document.activeElement).toBe(reason("Cheating or a bot"))
        expect(send().disabled).toBe(true)
    })

    it("sends the reason alone: the details are optional", async () => {
        const {reportPlayer, user} = setup()

        await user.click(reason("Cheating or a bot"))
        expect(reason("Cheating or a bot").getAttribute("aria-checked")).toBe("true")
        await user.click(send())

        expect(reportPlayer).toHaveBeenCalledWith({accountId: "account-1", reason: "cheating", text: ""})
        expect(screen.getByRole("status").textContent).toBe("Sent. Thank you!")
    })

    it("sends the details", async () => {
        const {reportPlayer, user} = setup()

        await user.click(reason("Offensive name"))
        await user.click(reason("Abuse in the chat"))
        await user.type(details(), "  it insults everyone  ")
        await user.click(send())

        expect(reportPlayer).toHaveBeenCalledWith(
            {accountId: "account-1", reason: "chat-abuse", text: "it insults everyone"})
    })

    it.each([
        [new SupportRejectedError(), "That was refused."],
        [new SupportReportedAlreadyError(), "You already reported this incident. For a new incident, select its message or try again in five minutes."],
    ])("says why %s refused it, and keeps the form", async (refusal, notice) => {
        const {user} = setup(vi.fn(async () => {
            throw refusal
        }))

        await user.click(reason("Something else"))
        await user.type(details(), "it never sleeps")
        await user.click(send())

        expect(screen.getByRole("alert").textContent).toBe(notice)
        expect(details().value).toBe("it never sleeps")
        expect(reason("Something else").getAttribute("aria-checked")).toBe("true")
    })
})
