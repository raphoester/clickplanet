// @vitest-environment jsdom
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {VoidRehearsal} from "../gen/grpc/void/v1/admin_pb.ts"
import {VoidPanel} from "./VoidPanel.tsx"

afterEach(cleanup)

const button = (name: string) => screen.findByRole("button", {name})
const orders = (a: FakeAdmin) => a.askedFor("controlVoidRehearsal")
async function confirm(label: string) {
    fireEvent.click(await button(label))
    fireEvent.click(await button("Yes, " + label.toLowerCase()))
}

function ongoing() {
    const a = new FakeAdmin()
    a.rehearsal = new VoidRehearsal({
        revision: "first", phase: "combat", elapsedMs: 30000, area: 470, hearts: 5, peak: 507,
        reference: 507, opening: 507, effective: 140, controls: {maxStrength: 300, strength: 100, automatic: true},
        players: {count: 12, effort: 40, tactics: "mixed", pattern: "steady", seed: 42},
        samples: [{area: 1}, {elapsedMs: 15000, area: 507}, {elapsedMs: 30000, area: 470}],
        response: "defend", responseLeftMs: 5000, growthLeft: 21,
    })
    return a
}

describe("the shared Void rehearsal", () => {
    it("prepares a crossing with the same invitation and power controls", async () => {
        const a = new FakeAdmin()
        render(<VoidPanel invasion={a} playerURL="https://test.example/practice"/>)
        fireEvent.change(await screen.findByLabelText("Starting point"), {target: {value: "channel"}})
        await button("Start crossing")
        await confirm("Invite players")
        expect(await screen.findByText(/Resume to start the crossing/)).toBeTruthy()
        expect(a.rehearsal.players?.scenario).toBe("channel")
        expect(screen.getByText("Sea links · 0 live · 24 pending")).toBeTruthy()
        expect(screen.queryByLabelText("Starting point")).toBeNull()
        await confirm("Resume")
        await button("Pause")
        expect(a.rehearsal.phase).toBe("combat")
        expect(a.rehearsal.paused).toBe(false)
    })

    it("stages a paused human match and keeps operator credentials out of the invite", async () => {
        const a = new FakeAdmin()
        render(<VoidPanel invasion={a} playerURL="https://test.example/practice"/>)
        fireEvent.click(await button("Humans only"))
        await confirm("Invite players")
        expect(await screen.findByText(/Players can join now/)).toBeTruthy()
        expect(screen.getByRole("link", {name: "Open player view"}).getAttribute("href")).toBe("https://test.example/practice#DEMO")
        expect(a.rehearsal.players?.count).toBe(0)
        expect(a.rehearsal.paused).toBe(true)
        await confirm("Resume")
        await button("Pause")
        expect(a.rehearsal.paused).toBe(false)
        expect(a.rehearsal.invitation).toBe("DEMO")
    })

    it("starts a rush only after confirmation and preserves the launch revision", async () => {
        const a = new FakeAdmin()
        render(<VoidPanel invasion={a}/>)
        fireEvent.click(await button("Ten coordinated attackers"))
        fireEvent.click(await button("Start eruption"))
        expect(orders(a)).toHaveLength(0)
        fireEvent.click(await button("Yes, start eruption"))
        expect(await screen.findByText(/Combat opens in 15s/)).toBeTruthy()
        expect(orders(a)).toEqual([{action: "start", revision: "demo",
            players: {scenario: "outbreak", count: 25, effort: 40, pattern: "rally", tactics: "focused", seed: 42}}])
        await confirm("Pause")
        expect(await button("Resume")).toBeTruthy()
        expect(orders(a)[1]).toEqual({action: "pause", revision: "demox"})
        await confirm("End rehearsal")
        expect(await button("Start eruption")).toBeTruthy()
        expect(a.rehearsal.area).toBe(0)
    })

    it("shows server samples and changes only the requested setting on a live run", async () => {
        const a = ongoing()
        render(<VoidPanel invasion={a}/>)
        expect(await screen.findByRole("img", {name: "From 1 to 470 occupied tiles"})).toBeTruthy()
        expect(screen.getByRole("heading", {name: "In combat 0:15"})).toBeTruthy()
        expect(screen.getByText(/Event time 0:00 to 0:30/)).toBeTruthy()
        expect(screen.getByText(/Contraction pauses expansion\. Energy income at 140% for 5s/)).toBeTruthy()
        await confirm("Strengthen")
        await screen.findByText("Base power · 125%")
        await confirm("Use manual")
        await button("Use automatic")
        await confirm("Block growth")
        await button("Allow growth")
        expect(orders(a)).toEqual([
            {action: "tune", revision: "first", controls: {maxStrength: 300, strength: 125, automatic: true, contain: false}},
            {action: "tune", revision: "firstx", controls: {maxStrength: 300, strength: 125, automatic: false, contain: false}},
            {action: "tune", revision: "firstxx", controls: {maxStrength: 300, strength: 125, automatic: false, contain: true}},
        ])
        expect(a.rehearsal.elapsedMs).toBe(30000)
        expect(a.rehearsal.area).toBe(470)
    })

    it("invalidates a pending question when the operator changes the group", async () => {
        const a = new FakeAdmin()
        render(<VoidPanel invasion={a}/>)
        fireEvent.click(await button("Start eruption"))
        await button("Yes, start eruption")
        fireEvent.click(await button("Everyone ignores it"))
        expect(screen.queryByText("Yes, start eruption")).toBeNull()
        fireEvent.change(screen.getByLabelText("Seed"), {target: {value: "bad"}})
        expect((await button("Start eruption")).hasAttribute("disabled")).toBe(true)
        expect(orders(a)).toEqual([])
    })

    it("shows a temporary growth restriction after the Void has more than doubled its area", async () => {
        const a = ongoing()
        Object.assign(a.rehearsal, {area: 1180, peak: 1180, reference: 1120, growthLeft: 0, response: "", effective: 100})
        render(<VoidPanel invasion={a}/>)
        expect(await screen.findByText("1180")).toBeTruthy()
        expect(screen.getByText(/30-second growth allowance is spent/)).toBeTruthy()
        expect(screen.getByText("30s growth allowance · 0 tiles left")).toBeTruthy()
    })

    it("sets maximum power with one confirmed action and shows the current income", async () => {
        const a = ongoing()
        render(<VoidPanel invasion={a}/>)
        await screen.findByText(/Contraction pauses expansion\. Energy income at 140% for 5s/)
        expect(screen.getByText("30s growth allowance · 21 tiles left")).toBeTruthy()
        await confirm("Max power")
        await screen.findByText("Base power · 300%")
        expect((await button("Max power")).hasAttribute("disabled")).toBe(true)
        expect(orders(a)).toEqual([{action: "tune", revision: "first", controls: {maxStrength: 300, strength: 300, automatic: true, contain: false}}])
    })

    it("refreshes after a conflict without replaying the refused order", async () => {
        const a = ongoing()
        const release = a.hold("controlVoidRehearsal")
        render(<VoidPanel invasion={a}/>)
        await confirm("End rehearsal")
        expect((await button("Pause")).hasAttribute("disabled")).toBe(true)
        a.rehearsal.revision = "another"
        a.rehearsal.paused = true
        release()
        await button("Resume")
        await waitFor(() => expect(screen.getByText(/Another order took effect/)).toBeTruthy())
        expect(orders(a)).toHaveLength(1)
    })

    it("reads again after a timeout but never resends launch", async () => {
        const a = new FakeAdmin()
        a.refuse("controlVoidRehearsal", Code.DeadlineExceeded)
        render(<VoidPanel invasion={a}/>)
        await confirm("Start eruption")
        await waitFor(() => expect(a.askedFor("getVoidRehearsal").length).toBeGreaterThan(1))
        expect(screen.getAllByText(/server took too long/)).toHaveLength(1)
        expect(orders(a)).toHaveLength(1)
    })
})
