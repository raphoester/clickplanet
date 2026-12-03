// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {CreditRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import CreditOffer from "./CreditOffer.tsx"
import {useFlagSubmissions} from "./submissionsStore.ts"

const submitter = (useCredit: FlagSubmitter["useCredit"]): FlagSubmitter => ({
    uploadPicture: vi.fn(), submitFlag: vi.fn(), myFlags: vi.fn(async () => ({submissions: [], held: [], credits: []})),
    appealSubmission: vi.fn(), setAnthem: vi.fn(), useCredit,
})

const TARGET = {kind: "flag", flag: "r-k3p9x2ma0b"} as const

afterEach(() => {
    cleanup()
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
})

describe("the flag time held", () => {
    it("shows nothing when none is held", () => {
        render(<CreditOffer submitter={submitter(vi.fn())} target={TARGET}/>)
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("offers each length once, and spends the first of it on the flag", async () => {
        useFlagSubmissions.setState({credits: [
            {id: "coins:2", period: "month"}, {id: "coins:1", period: "week"}, {id: "coins:3", period: "month"},
        ]})
        const useCredit = vi.fn(async () => {})
        render(<CreditOffer submitter={submitter(useCredit)} target={TARGET}/>)

        expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual(["Use 1 week", "Use 1 month"])
        await userEvent.setup().click(screen.getByRole("button", {name: "Use 1 month"}))

        expect(useCredit).toHaveBeenCalledWith("coins:2", TARGET)
        expect(screen.queryByRole("alert")).toBeNull()
    })

    it("says a refusal", async () => {
        useFlagSubmissions.setState({credits: [{id: "coins:1", period: "week"}]})
        const useCredit = vi.fn(async () => {
            throw new CreditRefusedError()
        })
        render(<CreditOffer submitter={submitter(useCredit)} target={TARGET}/>)

        await userEvent.setup().click(screen.getByRole("button", {name: "Use 1 week"}))

        expect((await screen.findByRole("alert")).textContent).toBe("You can't use it on this flag now.")
    })
})
