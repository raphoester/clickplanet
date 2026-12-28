// @vitest-environment jsdom
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import * as places from "../boards/places.ts"
import {FakeAdmin} from "../fakeAdmin.ts"
import {patch} from "../graffiti/testPlaces.ts"
import {WorldVoidStatus} from "../gen/grpc/void/v1/admin_pb.ts"
import {WorldVoidPanel} from "./WorldVoidPanel.tsx"

afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
})

const button = (name: string) => screen.findByRole("button", {name})
const orders = (a: FakeAdmin) => a.askedFor("controlWorldVoid")
const change = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), {target: {value}})
async function confirm(name: string) {
    fireEvent.click(await button(name))
    fireEvent.click(await button("Yes, " + name.toLowerCase()))
}
function combat() {
    const a = new FakeAdmin()
    a.worldVoid = new WorldVoidStatus({board: "earth-2", revision: "a", phase: "combat", area: 241, reference: 507,
        hearts: 4, effective: 140, power: 10.1, strikes: 4870n, liberated: 361n, response: "defend", responseBeats: 5,
        controls: {maxStrength: 300, strength: 100, automatic: true}, liveFilaments: 2, pendingFilaments: 8})
    return a
}

describe("Void on the live map", () => {
    it.each([[5, 95], [10, 190]])("distinguishes %i moving hearts from a paid birth", async (movingHearts, colonyTiles) => {
        const a = combat()
        a.worldVoid = new WorldVoidStatus({board: "earth-2", phase: "combat", origin: 1, hearts: 150, area: 16000,
            migration: {fromTile: 70, toTile: 220, remainingBeats: 4, flightBeats: 6},
            seedWindow: {movingHearts, colonyTiles}})
        render(<WorldVoidPanel invasion={a}/>)
        expect(await screen.findByText("Group in flight · #70 → #220")).toBeTruthy()
        expect(screen.getByText(`${movingHearts} hearts move with ${colonyTiles} tiles and keep their energy.`)).toBeTruthy()
        expect(screen.queryByText(/108 of 144/)).toBeNull()
        expect(orders(a)).toEqual([])
    })

    it("reads the server trend and temporary recovery without changing base power", async () => {
        const a = combat()
        a.worldVoid = new WorldVoidStatus({board: "earth-2", phase: "combat", controls: {strength: 175, automatic: true},
            trend: {beats: 200, initialFronts: 5, finalFronts: 3, initialArea: 1900, finalArea: 1510,
                births: 6, deaths: 12, paidStrikes: 54n, paid: 200n, declining: true, recoveryPoints: 25, recoveryBeats: 80}})
        render(<WorldVoidPanel invasion={a}/>)
        const trend = await screen.findByLabelText("Colony trend")
        expect(Array.from(trend.querySelectorAll("dd"), n => n.textContent)).toEqual(["6 / 12", "5 → 3", "-390", "27.0%"])
        expect(screen.getByText("Sustained losses")).toBeTruthy()
        expect(screen.getByText("Quiet hearts +25 power points · 120s left")).toBeTruthy()
        expect(screen.getByText("Base power · 175%")).toBeTruthy()
        expect(orders(a)).toEqual([])
    })

    it("shows the frozen group cooldown independently of population and ordinary births", async () => {
        const a = combat()
        a.worldVoid = new WorldVoidStatus({board: "earth-2", phase: "combat", origin: 1, hearts: 148, area: 16000,
            groupRestBeats: 201, seedWindow: {suspended: true}})
        render(<WorldVoidPanel invasion={a}/>)
        expect(await screen.findByText("Group transfers recovering")).toBeTruthy()
        expect(screen.queryByText(/148 \/ \d+ hearts/)).toBeNull()
        expect(screen.getByText("Cooldown 5:02 · on hold")).toBeTruthy()
        expect(orders(a)).toEqual([])
    })

    it("keeps the original eruption separate from new spores and current colonies", async () => {
        const a = combat()
        a.worldVoid = new WorldVoidStatus({board: "earth-2", phase: "combat", origin: 1, hearts: 3, area: 800, heartsByLevel: [1, 0, 1, 0, 1],
            migration: {fromTile: 70, toTile: 220, remainingBeats: 4, flightBeats: 6},
            destination: {latitude: 30, longitude: 44},
            colonies: [{site: {tile: 1}, hearts: 1, phase: "defending"},
                {site: {tile: 80}, hearts: 2, phase: "advancing"}]})
        render(<WorldVoidPanel invasion={a}/>)
        expect(await screen.findByText("Spore in flight · #70 → #220")).toBeTruthy()
        expect(screen.getByText("Landing in 6s")).toBeTruthy()
        const levels = screen.getByLabelText("Hearts by level")
        expect(Array.from(levels.querySelectorAll("dd"), n => n.textContent)).toEqual(["1", "0", "1", "0", "1"])
        expect(screen.getByText(/The parent stays in place/)).toBeTruthy()
        expect(screen.getByText("In combat · #1")).toBeTruthy()
        fireEvent.click(screen.getByText("Living colonies · 2"))
        expect(screen.getByText("#1 · defending · 1 heart")).toBeTruthy()
        expect(screen.getByText("#80 · advancing · 2 hearts")).toBeTruthy()
        expect(orders(a)).toEqual([])
    })

    it("requires a preview and confirms its exact origin, board and held count before sending an order", async () => {
        const a = new FakeAdmin()
        render(<WorldVoidPanel invasion={a}/>)
        await screen.findByLabelText("Origin placement")
        change("Starting fronts", "2")
        change("Origin placement", "tile")
        const origin = screen.getByLabelText("Origin tile")
        expect(screen.queryByText("Start live event")).toBeNull()
        fireEvent.change(origin, {target: {value: "-4"}})
        expect((await button("Preview eruption")).hasAttribute("disabled")).toBe(true)
        change("Origin placement", "auto")
        fireEvent.click(await button("Preview eruption"))
        expect(await screen.findByText("67501")).toBeTruthy()
        expect(a.askedFor("getWorldVoid").at(-1)).toEqual({preview: true, fronts: 2, origin: 0, spore: 0})
        fireEvent.click(await button("Start live event"))
        expect(screen.getByText(/Launch on earth-2 at tile 67501.*145542.*800.*12 already held/)).toBeTruthy()
        change("Origin placement", "tile")
        change("Origin tile", "91")
        expect(screen.queryByText("Yes, start live event")).toBeNull()
        expect(orders(a)).toEqual([])
        fireEvent.click(await button("Preview eruption"))
        fireEvent.change(await screen.findByLabelText("Base power"), {target: {value: "125"}})
        fireEvent.click(screen.getByLabelText("Block growth after the wave"))
        await confirm("Start live event")
        expect(await screen.findByText(/Strikes open in 15s.*Growth will then stop/)).toBeTruthy()
        expect(orders(a)).toEqual([{action: "start", board: "earth-2", revision: "earth", fronts: 2, origin: 91, spore: 145542,
            controls: {maxStrength: 300, strength: 125, automatic: true, contain: true}}])
        expect(a.askedFor("controlVoidRehearsal")).toHaveLength(0)
        expect(a.rehearsal.phase).toBe("idle")
    })

    it("resolves decimal coordinates before launch and retracts confirmation on every placement change", async () => {
        const a = new FakeAdmin()
        render(<WorldVoidPanel invasion={a}/>)
        await screen.findByLabelText("Starting fronts")
        change("Starting fronts", "2")
        change("Origin placement", "gps")
        change("Origin latitude", "48,85")
        expect((await button("Preview eruption")).hasAttribute("disabled")).toBe(true)
        change("Origin longitude", "181")
        expect((await button("Preview eruption")).hasAttribute("disabled")).toBe(true)
        change("Origin longitude", "2.35")
        change("Spore landing placement", "gps")
        fireEvent.paste(screen.getByLabelText("Spore landing latitude"), {clipboardData: {getData: () => "40.71, -74.01"}})
        fireEvent.click(await button("Preview eruption"))
        const link = await screen.findByRole("link", {name: /48.8000, 2.3000/})
        expect(link.getAttribute("href")).toContain("lat=48.8000&lon=2.3000")
        expect(screen.getAllByText(/from pin/)).toHaveLength(2)
        expect(a.askedFor("getWorldVoid").at(-1)).toEqual({preview: true, fronts: 2, origin: 0, spore: 0,
            originCoordinates: {latitude: 48.85, longitude: 2.35}, sporeCoordinates: {latitude: 40.71, longitude: -74.01}})
        fireEvent.click(await button("Start live event"))
        change("Spore landing longitude", "0")
        expect(screen.queryByText("Yes, start live event")).toBeNull()
        change("Spore landing placement", "tile")
        change("Spore landing tile", "3456")
        fireEvent.click(await button("Preview eruption"))
        await screen.findByText("3456")
        fireEvent.click(await button("Start live event"))
        change("Starting fronts", "1")
        expect(screen.queryByText("Yes, start live event")).toBeNull()
        expect(screen.queryByLabelText("Spore landing placement")).toBeNull()
        expect(orders(a)).toEqual([])
        fireEvent.click(await button("Preview eruption"))
        await screen.findByText("400")
        expect(a.askedFor("getWorldVoid").at(-1)).toEqual({preview: true, origin: 0, spore: 0, fronts: 1,
            originCoordinates: {latitude: 48.85, longitude: 2.35}})
        fireEvent.click(await button("Start live event"))
        expect(screen.getByText(/with one front.*400/)).toBeTruthy()
        fireEvent.click(await button("Yes, start live event"))
        await button("Pause")
        expect(orders(a)).toEqual([{action: "start", board: "earth-2", revision: "earth", fronts: 1, origin: 67501, spore: 0,
            controls: {maxStrength: 300, strength: 175, automatic: true, contain: false}}])
        expect(screen.queryByText(/Spore landing in/)).toBeNull()
    })

    it("loads the map only on demand and a tap sets the selected front without sending a command", async () => {
        const a = new FakeAdmin()
        const load = vi.spyOn(places, "loadPlaces").mockResolvedValue(patch(45, -90, 8).places)
        vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null)
        render(<WorldVoidPanel invasion={a}/>)
        const pick = await button("Pick on map for Spore landing")
        change("Starting fronts", "2")
        expect(load).not.toHaveBeenCalled()
        fireEvent.click(pick)
        const map = await screen.findByRole("img", {name: "Choose Spore landing on earth-2"})
        expect(load).toHaveBeenCalledWith("earth-2")
        const point = {pointerId: 1, pointerType: "touch", clientX: 160, clientY: 80}
        fireEvent.pointerDown(map, point)
        fireEvent.pointerUp(map, point)
        expect(screen.getByDisplayValue("-90")).toBeTruthy()
        expect(screen.getByDisplayValue("45")).toBeTruthy()
        expect(a.askedFor("getWorldVoid")).toEqual([{}])
        fireEvent.click(await button("Preview eruption"))
        await screen.findByText("145542")
        expect(a.askedFor("getWorldVoid").at(-1)).toEqual({preview: true, origin: 0, spore: 0, fronts: 2,
            sporeCoordinates: {latitude: 45, longitude: -90}})
        expect(orders(a)).toEqual([])
    })

    it("previews five sites and launches only their confirmed IDs, including automatic and GPS landings", async () => {
        const a = new FakeAdmin()
        render(<WorldVoidPanel invasion={a}/>)
        expect((await screen.findByLabelText("Starting fronts") as HTMLSelectElement).value).toBe("5")
        change("Spore landing placement", "tile")
        change("Spore landing tile", "202")
        expect(screen.getByDisplayValue("202")).toBeTruthy()
        expect(screen.queryByRole("option", {name: /6 fronts/})).toBeNull()
        change("Front 3 placement", "tile")
        change("Front 3 tile", "303")
        change("Front 5 placement", "gps")
        change("Front 5 latitude", "0")
        expect((await button("Preview eruption")).hasAttribute("disabled")).toBe(true)
        change("Front 5 longitude", "34.2")
        fireEvent.click(await button("Preview eruption"))
        await screen.findByText("2000")
        expect(screen.getByText("30")).toBeTruthy()
        expect(screen.getByText("Shielded tiles").nextElementSibling?.textContent).toBe("7")
        expect(a.askedFor("getWorldVoid").at(-1)).toEqual({preview: true, origin: 0, spore: 202, fronts: 5,
            extraSites: [{tile: 303}, {tile: 0}, {tile: 0, coordinates: {latitude: 0, longitude: 34.2}}]})
        fireEvent.click(await button("Start live event"))
        expect(screen.getByText(/67501.*202.*303.*180002.*180003.*2000/)).toBeTruthy()
        expect(screen.getByText(/7 shielded tiles will be covered temporarily/)).toBeTruthy()
        change("Front 3 tile", "304")
        expect(screen.queryByText("Yes, start live event")).toBeNull()
        expect(orders(a)).toEqual([])
        fireEvent.click(await button("Preview eruption"))
        await confirm("Start live event")
        await screen.findByText(/#67501.*#202.*#304.*#180002.*#180003/)
        expect(orders(a)).toEqual([{action: "start", revision: "earth", board: "earth-2", fronts: 5,
            origin: 67501, spore: 202, extraTiles: [304, 180002, 180003], controls: {maxStrength: 300, strength: 175, automatic: true, contain: false}}])
    })

    it("discards removed sites and rejects missing or duplicate preview destinations", async () => {
        const a = new FakeAdmin()
        const get = a.getWorldVoid.bind(a)
        vi.spyOn(a, "getWorldVoid").mockImplementation(async req => {
            const result = await get(req)
            if (req.preview && result.event) {
                if (req.fronts === 5) result.event.extraSites.pop()
                if (req.fronts === 4) result.event.extraSites[1].tile = result.event.origin
            }
            return result
        })
        render(<WorldVoidPanel invasion={a}/>)
        await screen.findByLabelText("Starting fronts")
        change("Starting fronts", "5")
        change("Front 5 placement", "tile")
        change("Front 5 tile", "555")
        for (const n of ["5", "4"]) {
            change("Starting fronts", n)
            fireEvent.click(await button("Preview eruption"))
            await screen.findByText(/another operator changed/)
            expect(screen.queryByText("Start live event")).toBeNull()
        }
        change("Starting fronts", "3")
        expect(screen.queryByDisplayValue("555")).toBeNull()
        fireEvent.click(await button("Preview eruption"))
        await screen.findByText("1200")
        await confirm("Start live event")
        await waitFor(() => expect(orders(a)).toMatchObject([{fronts: 3, extraTiles: [180001]}]))
    })

    it("never offers a launch if the response silently adds a second front", async () => {
        const a = new FakeAdmin()
        const get = a.getWorldVoid.bind(a)
        vi.spyOn(a, "getWorldVoid").mockImplementation(req => get({...req, fronts: 2}))
        render(<WorldVoidPanel invasion={a}/>)
        await screen.findByLabelText("Starting fronts")
        change("Starting fronts", "1")
        fireEvent.click(await button("Preview eruption"))
        await screen.findByText(/another operator changed/)
        expect(screen.queryByText("Start live event")).toBeNull()
        expect(orders(a)).toEqual([])
    })

    it("shows the temporary income boost and preserves other settings when intervening", async () => {
        const a = combat()
        render(<WorldVoidPanel invasion={a}/>)
        expect(await screen.findByText(/Contraction pauses expansion\. Energy income at 140% for 8s/)).toBeTruthy()
        expect(screen.getByText(/Sea links · 2 live · 8 pending/)).toBeTruthy()
        await confirm("Block growth")
        await button("Allow growth")
        await confirm("Max power")
        await screen.findByText("Base power · 300%")
        await confirm("Use manual")
        await button("Use automatic")
        await confirm("Weaken")
        await screen.findByText("Base power · 275%")
        expect(orders(a).at(-1)).toEqual({action: "tune", revision: "a!!!", board: "earth-2",
            controls: {maxStrength: 300, strength: 275, automatic: false, contain: true}})
        await confirm("Pause")
        await button("Resume")
        await confirm("Resume")
        await button("Pause")
        await confirm("Stop live event")
        expect(await screen.findByText("Event stopped")).toBeTruthy()
        expect(screen.queryByText("Pause")).toBeNull()
        expect(orders(a).at(-1)).toEqual({action: "stop", revision: "a!!!!!!", board: "earth-2"})
    })

    it("applies an exact live power after confirmation and preserves the other switches", async () => {
        const a = combat()
        a.worldVoid.controls!.strength = 75
        a.worldVoid.controls!.contain = true
        render(<WorldVoidPanel invasion={a}/>)
        const label = "Target power (%)"
        await screen.findByLabelText(label)
        expect(screen.getByText(/100% is the baseline.*aid between hearts/)).toBeTruthy()
        const set = await button("Set power")
        for (const invalid of ["", "9", "110.5", "301", "75"]) {
            change(label, invalid)
            expect(set.hasAttribute("disabled")).toBe(true)
        }
        change(label, "242")
        fireEvent.click(await button("Set power"))
        await button("Yes, set power")
        change(label, "10")
        expect(screen.queryByText("Yes, set power")).toBeNull()
        expect(orders(a)).toHaveLength(0)
        await confirm("Set power")
        await screen.findByText("Base power · 10%")
        expect((await button("Weaken")).hasAttribute("disabled")).toBe(true)
        expect(orders(a)).toEqual([{action: "tune", revision: "a", board: "earth-2",
            controls: {maxStrength: 300, strength: 10, automatic: true, contain: true}}])
        await confirm("Reset power")
        await screen.findByText("Base power · 100%")
    })

    it("uses the previous limits against an older game server during rollout", async () => {
        const a = combat()
        a.worldVoid.controls!.maxStrength = 0
        render(<WorldVoidPanel invasion={a}/>)
        await confirm("Max power")
        await screen.findByText("Base power · 200%")
        expect(screen.queryByText(/aid between hearts/)).toBeNull()
        expect(orders(a)).toEqual([{action: "tune", revision: "a", board: "earth-2",
            controls: {strength: 200, automatic: true, contain: false}}])
    })

    it("does not resend an ambiguous order and refreshes the map", async () => {
        const a = combat()
        a.refuse("controlWorldVoid", Code.DeadlineExceeded)
        render(<WorldVoidPanel invasion={a}/>)
        await confirm("Stop live event")
        await screen.findByText(/server took too long/)
        await waitFor(() => expect(a.askedFor("getWorldVoid").length).toBeGreaterThan(1))
        expect(orders(a)).toHaveLength(1)
    })

    it("rejects a stale confirmation and adopts the other operator's revision", async () => {
        const a = combat()
        render(<WorldVoidPanel invasion={a}/>)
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
        const view = render(<WorldVoidPanel invasion={a}/>)
        await screen.findByText(/Unavailable while an arena/)
        expect(screen.queryByText("Preview eruption")).toBeNull()
        view.unmount()
        a.refuse("getWorldVoid", Code.PermissionDenied)
        render(<WorldVoidPanel invasion={a}/>)
        await waitFor(() => expect(a.askedFor("getWorldVoid").length).toBe(2))
        expect(screen.queryByText("Start live event")).toBeNull()
    })
})
