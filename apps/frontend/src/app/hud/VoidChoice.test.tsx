// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import {VoidChoice, VoidDock} from "./VoidChoice.tsx"

afterEach(cleanup)

const opening = {epoch: 11, seq: 47}
const status = {area: 25, hearts: 1, remainingBeats: 0, paused: false, support: {opening, cost: 4, left: 1}}
const button = (name: string) => screen.getByRole<HTMLButtonElement>("button", {name})
const side = (changeableAt: number, supporting = true) => ({
    countryId: "fr", occupation: {opening, supporting, changeableAt},
})

describe("Void allegiance", () => {
    it("keeps the locator independent and requires confirmation before joining", async () => {
        const choose = vi.fn().mockResolvedValue(undefined)
        const go = vi.fn()
        render(<VoidChoice status={status} disabled={false} choose={choose}>
            <button type="button" onClick={go}>Locate</button>
        </VoidChoice>)
        fireEvent.click(button("Locate"))
        expect(go).toHaveBeenCalledOnce()
        fireEvent.click(button("Join"))
        expect(screen.getByRole("dialog", {name: "Join the Void"})).toBeTruthy()
        expect(screen.getByText(/4 normal clicks/)).toBeTruthy()
        expect(screen.getByText(/Void chat.*Bonuses, missions and clashes are disabled/)).toBeTruthy()
        expect(screen.getByText(/1 hour/)).toBeTruthy()
        fireEvent.click(button("Cancel"))
        expect(choose).not.toHaveBeenCalled()
        fireEvent.click(button("Join"))
        fireEvent.click(button("Confirm"))
        expect(choose).toHaveBeenCalledWith(true)
        await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull())
    })

    it("does not offer a pledge on a paused or older server and leaves the locator visible", () => {
        const view = render(<VoidChoice status={{...status, paused: true}} disabled={false} choose={vi.fn()}>Locate</VoidChoice>)
        expect(screen.getByText("Locate")).toBeTruthy()
        expect(screen.queryByRole("button")).toBeNull()
        view.rerender(<VoidChoice status={{...status, support: undefined}} disabled={false} choose={vi.fn()}>Locate</VoidChoice>)
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("keeps a supporter on their side until the wait ends, with an exit during a pause", async () => {
        const choose = vi.fn().mockResolvedValue(undefined)
        const props = {choose, disabled: false, allegiance: side(Date.now() + 55 * 60_000)}
        const view = render(<VoidChoice {...props} status={status}/>)
        fireEvent.click(button("Leave"))
        expect(screen.getByRole("dialog", {name: "Return to my flag"})).toBeTruthy()
        expect(screen.getByText(/You can switch sides at/)).toBeTruthy()
        expect(screen.queryByText(/1 hour to rejoin this invasion/)).toBeNull()
        expect(screen.getByRole<HTMLButtonElement>("button", {name: /55/}).disabled).toBe(true)
        view.rerender(<VoidChoice {...props} status={{...status, paused: true}}/>)
        expect(screen.getByText(/1 hour to rejoin this invasion/)).toBeTruthy()
        fireEvent.click(button("Confirm"))
        expect(choose).toHaveBeenCalledWith(false)
        await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull())
    })

    it("keeps confirmation open after a refused change", async () => {
        const choose = vi.fn().mockRejectedValue(new Error("stale"))
        render(<VoidChoice status={status} allegiance={side(0, false)} disabled={false} choose={choose}/>)
        fireEvent.click(button("Join the Void"))
        fireEvent.click(button("Confirm"))
        expect(await screen.findByRole("alert")).toBeTruthy()
        expect(button("Confirm").disabled).toBe(false)
    })

    it("uses the bonus slot to find the front and reports a closed spending window", () => {
        const go = vi.fn()
        const view = render(<VoidDock status={status} go={go}/>)
        fireEvent.click(button("Tap land next to the Void"))
        expect(go).toHaveBeenCalledOnce()
        view.rerender(<VoidDock status={{...status, support: {...status.support, left: 0}}} go={go}/>)
        expect(button("Team limit reached")).toBeTruthy()
        view.rerender(<VoidDock status={{...status, paused: true}} go={go}/>)
        expect(button("Paused")).toBeTruthy()
        view.rerender(<VoidDock status={{...status, remainingBeats: 2}} go={go}/>)
        expect(button("Growth on hold")).toBeTruthy()
    })
})
