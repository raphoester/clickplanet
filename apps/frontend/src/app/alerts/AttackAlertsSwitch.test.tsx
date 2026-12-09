// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import AttackAlertsSwitch from "./AttackAlertsSwitch.tsx"
import {usePush} from "./pushStore.ts"
import {PushState, WebPush} from "./webPush.ts"

afterEach(() => {
    cleanup()
    usePush.setState(usePush.getInitialState(), true)
})

function shown(state: PushState) {
    usePush.getState().set(state)
    const push = {turnOn: vi.fn(async () => "on"), turnOff: vi.fn(async () => {}), read: vi.fn(async () => "off")}
    render(<ul><AttackAlertsSwitch push={push as unknown as WebPush}/></ul>)
    return push
}

describe("AttackAlertsSwitch", () => {
    it("is not there where push cannot work, or before the browser is read", () => {
        for (const state of ["unsupported", "unknown"] as const) {
            shown(state)
            expect(screen.queryByRole("switch")).toBeNull()
            cleanup()
        }
    })

    it("turns the alerts on, as a yes does", async () => {
        const push = shown("off")

        fireEvent.click(screen.getByRole("switch", {name: "Attack alerts"}))

        expect(push.turnOn).toHaveBeenCalledWith(undefined)
        await waitFor(() => expect(screen.getByRole("switch")).toHaveProperty("checked", true))
    })

    it("turns them off", async () => {
        const push = shown("on")
        expect(screen.getByRole("switch")).toHaveProperty("checked", true)

        fireEvent.click(screen.getByRole("switch"))

        expect(push.turnOff).toHaveBeenCalledTimes(1)
        await waitFor(() => expect(screen.getByRole("switch")).toHaveProperty("checked", false))
    })

    it("shows the browser's state when the server did not hear the off", async () => {
        const push = shown("on")
        push.turnOff.mockRejectedValueOnce(new Error("unavailable"))
        vi.spyOn(console, "error").mockImplementation(() => {})

        fireEvent.click(screen.getByRole("switch"))

        await waitFor(() => expect(screen.getByRole("switch")).toHaveProperty("checked", false))
        expect(push.read).toHaveBeenCalledTimes(1)
    })

    it("cannot be turned on while the browser blocks them", () => {
        shown("blocked")

        expect(screen.getByRole("switch")).toHaveProperty("disabled", true)
        expect(screen.getByText("Blocked in your browser")).toBeTruthy()
    })
})
