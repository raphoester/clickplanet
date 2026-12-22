// @vitest-environment jsdom
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {WorldVoidStatus} from "../gen/grpc/planet/v1/admin_pb.ts"
import {WorldVoidPanel} from "./WorldVoidPanel.tsx"

afterEach(cleanup)

const button = (name: string) => screen.findByRole("button", {name})
const orders = (a: FakeAdmin) => a.askedFor("controlWorldVoid")
async function confirm(name: string) {
    fireEvent.click(await button(name))
    fireEvent.click(await button("Yes, " + name.toLowerCase()))
}
function combat() {
    const a = new FakeAdmin()
    a.worldVoid = new WorldVoidStatus({board: "earth-2", revision: "a", phase: "combat", area: 241, reference: 507,
        hearts: 4, effective: 140, power: 10.1, strikes: 4870n, liberated: 361n, response: "defend", responseBeats: 5,
        controls: {strength: 100, automatic: true}, liveFilaments: 2, pendingFilaments: 8})
    return a
}

describe("Void on the live map", () => {
    it("requires a preview and confirms its exact origin, board and held count before sending an order", async () => {
        const a = new FakeAdmin()
        render(<WorldVoidPanel planet={a}/>)
        const origin = await screen.findByLabelText("Origin tile")
        expect(screen.queryByText("Start live event")).toBeNull()
        fireEvent.change(origin, {target: {value: "-4"}})
        expect((await button("Preview eruption")).hasAttribute("disabled")).toBe(true)
        fireEvent.change(origin, {target: {value: ""}})
        fireEvent.click(await button("Preview eruption"))
        expect(await screen.findByText("67501")).toBeTruthy()
        expect(a.askedFor("getWorldVoid").at(-1)).toEqual({preview: true, origin: 0})
        fireEvent.click(await button("Start live event"))
        expect(screen.getByText(/Launch on earth-2 at tile 67501.*145542.*800.*12 already held/)).toBeTruthy()
        fireEvent.change(origin, {target: {value: "91"}})
        expect(screen.queryByText("Yes, start live event")).toBeNull()
        expect(orders(a)).toEqual([])
        fireEvent.click(await button("Preview eruption"))
        fireEvent.change(await screen.findByLabelText("Base power"), {target: {value: "125"}})
        fireEvent.click(screen.getByLabelText("Block growth after the wave"))
        await confirm("Start live event")
        expect(await screen.findByText(/Strikes open in 15s.*Growth will then stop/)).toBeTruthy()
        expect(orders(a)).toEqual([{action: "start", board: "earth-2", revision: "earth", origin: 91, spore: 145542,
            controls: {strength: 125, automatic: true, contain: true}}])
        expect(a.askedFor("controlVoidRehearsal")).toHaveLength(0)
        expect(a.rehearsal.phase).toBe("idle")
    })

    it("shows the temporary income boost and preserves other settings when intervening", async () => {
        const a = combat()
        render(<WorldVoidPanel planet={a}/>)
        expect(await screen.findByText(/Contraction pauses expansion\. Energy income at 140% for 8s/)).toBeTruthy()
        expect(screen.getByText(/Sea links · 2 live · 8 pending/)).toBeTruthy()
        await confirm("Block growth")
        await button("Allow growth")
        await confirm("Max power")
        await screen.findByText("Base power · 200%")
        await confirm("Use manual")
        await button("Use automatic")
        await confirm("Weaken")
        await screen.findByText("Base power · 175%")
        expect(orders(a).at(-1)).toEqual({action: "tune", revision: "a!!!", board: "earth-2",
            controls: {strength: 175, automatic: false, contain: true}})
        await confirm("Pause")
        await button("Resume")
        await confirm("Resume")
        await button("Pause")
        await confirm("Stop live event")
        expect(await screen.findByText("Event stopped")).toBeTruthy()
        expect(screen.queryByText("Pause")).toBeNull()
        expect(orders(a).at(-1)).toEqual({action: "stop", revision: "a!!!!!!", board: "earth-2"})
    })

    it("does not resend an ambiguous order and refreshes the map", async () => {
        const a = combat()
        a.refuse("controlWorldVoid", Code.DeadlineExceeded)
        render(<WorldVoidPanel planet={a}/>)
        await confirm("Stop live event")
        await screen.findByText(/server took too long/)
        await waitFor(() => expect(a.askedFor("getWorldVoid").length).toBeGreaterThan(1))
        expect(orders(a)).toHaveLength(1)
    })

    it("rejects a stale confirmation and adopts the other operator's revision", async () => {
        const a = combat()
        render(<WorldVoidPanel planet={a}/>)
        fireEvent.click(await button("Pause"))
        a.worldVoid.revision = "another"
        a.worldVoid.paused = true
        fireEvent.click(await button("Yes, pause"))
        await button("Resume")
        expect(await screen.findByText(/another operator changed/)).toBeTruthy()
        expect(orders(a)).toEqual([{revision: "a", action: "pause", board: "earth-2"}])
    })

    it("never offers a launch in the arena or while permission is missing", async () => {
        const a = new FakeAdmin()
        a.worldVoid.phase = "arena"
        const view = render(<WorldVoidPanel planet={a}/>)
        await screen.findByText(/Unavailable while an arena/)
        expect(screen.queryByText("Preview eruption")).toBeNull()
        view.unmount()
        a.refuse("getWorldVoid", Code.PermissionDenied)
        render(<WorldVoidPanel planet={a}/>)
        await waitFor(() => expect(a.askedFor("getWorldVoid").length).toBe(2))
        expect(screen.queryByText("Start live event")).toBeNull()
    })
})
