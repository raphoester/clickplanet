// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import EmailsSwitch from "./EmailsSwitch.tsx"

afterEach(cleanup)

const emailsWith = (on: boolean) => ({
    emailsOn: vi.fn(async () => on),
    setEmailsOn: vi.fn(async (on: boolean) => on),
})

const toggle = async () => await screen.findByRole("switch", {name: "Marketing emails"}) as HTMLInputElement

describe("EmailsSwitch", () => {
    it("shows the choice promo keeps", async () => {
        render(<EmailsSwitch emails={emailsWith(false)}/>)

        expect((await toggle()).checked).toBe(false)
    })

    it("sends the choice and shows the one stored", async () => {
        const emails = emailsWith(true)
        render(<EmailsSwitch emails={emails}/>)

        await userEvent.click(await toggle())

        expect(emails.setEmailsOn).toHaveBeenCalledWith(false)
        expect((await toggle()).checked).toBe(false)
    })

    it("says a choice was refused, and shows the one kept", async () => {
        const emails = emailsWith(true)
        emails.setEmailsOn.mockRejectedValue(new Error("down"))
        render(<EmailsSwitch emails={emails}/>)

        await userEvent.click(await toggle())

        expect(await screen.findByRole("alert")).toBeDefined()
        expect((await toggle()).checked).toBe(true)
    })

    it("is not shown until the server says", () => {
        render(<EmailsSwitch emails={{emailsOn: () => new Promise(() => undefined), setEmailsOn: vi.fn()}}/>)

        expect(screen.queryByRole("switch")).toBeNull()
    })
})
