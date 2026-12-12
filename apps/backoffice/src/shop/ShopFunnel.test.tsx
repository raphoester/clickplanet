// @vitest-environment jsdom
import {Timestamp} from "@bufbuild/protobuf"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import {GetJourneyFunnelResponse} from "../gen/grpc/shop/v1/admin_pb.ts"
import {ShopFunnel} from "./ShopFunnel.tsx"

afterEach(cleanup)

const report = new GetJourneyFunnelResponse({
    since: Timestamp.fromDate(new Date("2026-12-01T00:00:00Z")),
    until: Timestamp.fromDate(new Date("2026-12-07T12:15:00Z")),
    firstReport: Timestamp.fromDate(new Date("2026-12-02T03:04:00Z")),
    steps: [{event: "intent", accounts: 4, interactions: 8}],
    prompted: 6, returned: 2, pending: 2, capped: true,
    sales: {excluded: {test: 2}, created: 8, payments: 6, payers: 5, repeatPayers: 1, takenBack: 1, cosmeticPayments: 2,
        outcomes: {knownBuyers: 5, pending: 2, failed: 1, expired: 1, paid: 3, reversed: 1},
        active: {accounts: 10, payers: 2, grossEurCents: 800n}},
})

describe("ShopFunnel", () => {
    it("does not imply an experiment ran or converted at zero when no arm has observations", async () => {
        render(<ShopFunnel client={{getJourneyFunnel: async () => new GetJourneyFunnelResponse()}}/>)
        await screen.findByText(/No matching browser reports/)
        fireEvent.change(screen.getByLabelText("Experiment"), {target: {value: "variant"}})
        fireEvent.click(screen.getByRole("button", {name: "Apply filters"}))
        expect(await screen.findByText(/No experiment observations/)).toBeTruthy()
        expect(screen.getByText(/No sign-in prompts observed/)).toBeTruthy()
        expect(screen.queryByText("No return")).toBeNull()
        expect(screen.queryByText("Paying conversion")).toBeNull()
    })

    it("keeps reports, closed prompts and matched account sales separate", async () => {
        render(<ShopFunnel client={{getJourneyFunnel: async () => report}}/>)
        const row = await screen.findByRole("row", {name: /Purchase intent/})
        expect(within(row).getByText("4")).toBeTruthy()
        expect(within(row).getByText("8")).toBeTruthy()
        expect(screen.getByText("2 (50%)")).toBeTruthy()
        expect(screen.getByText("20%")).toBeTruthy()
        expect(screen.getByText("€0.80")).toBeTruthy()
        expect(screen.getByText(/daily site limit/)).toBeTruthy()
        expect(screen.getByText(/Neither proves abandonment/)).toBeTruthy()
        expect(screen.getByText(/Excluded 2 test and 0 unclassified/)).toBeTruthy()
        expect(screen.getByText("Pending").nextSibling?.textContent).toBe("2")
        expect(screen.getByText("Expired").nextSibling?.textContent).toBe("1")
        expect(screen.getByText("Failed").nextSibling?.textContent).toBe("1")
        expect(screen.getByText("Including cosmetics").nextSibling?.textContent).toBe("2")
    })

    it("keeps historical frame filters and lets the operator select each country set", async () => {
        const getJourneyFunnel = vi.fn(async () => new GetJourneyFunnelResponse())
        render(<ShopFunnel client={{getJourneyFunnel}}/>)
        await screen.findByText(/No matching browser reports/)
        for (const [name, id] of [
            ["Sunwing frame", "nameplate.solar"], ["Polar ice frame", "nameplate.aurora"],
            ["Tidal frame", "nameplate.tidal"], ["Orbit frame", "frame.orbit"],
            ["Poland set", "pack.pl"], ["Palau set", "pack.pw"],
        ]) {
            expect(screen.getByRole<HTMLOptionElement>("option", {name}).value).toBe(id)
        }
        fireEvent.change(screen.getByLabelText("Product"), {target: {value: "pack.pw"}})
        fireEvent.click(screen.getByRole("button", {name: "Apply filters"}))
        await screen.findByText(/product = pack.pw/)
        expect(getJourneyFunnel).toHaveBeenLastCalledWith(expect.objectContaining({product: "pack.pw"}), expect.anything())
    })

    it("applies the selected season and omits unavailable sales", async () => {
        const getJourneyFunnel = vi.fn(async () => new GetJourneyFunnelResponse())
        render(<ShopFunnel client={{getJourneyFunnel}}/>)
        await screen.findByText(/No matching browser reports/)
        fireEvent.change(screen.getByLabelText("Product"), {target: {value: "supporter"}})
        fireEvent.change(screen.getByLabelText("Season number"), {target: {value: "2"}})
        fireEvent.change(screen.getByLabelText("Account at event"), {target: {value: "guest"}})
        fireEvent.click(screen.getByRole("button", {name: "Apply filters"}))
        await screen.findByText(/product = supporter.2/)
        expect(getJourneyFunnel).toHaveBeenLastCalledWith(expect.objectContaining({product: "supporter.2", accountType: "guest", days: 7}), expect.anything())
        expect(screen.getByText(/Sales are unavailable/)).toBeTruthy()
        expect(screen.queryByText("Checkouts created")).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Reset"}))
        await screen.findByText("All segments")
    })

    it("shows failed reads, retries, and distinguishes unknown numbers from zero", async () => {
        const getJourneyFunnel = vi.fn(async () => new GetJourneyFunnelResponse({sales: {excluded: {}, active: {}}}))
            .mockRejectedValueOnce(new Error("offline"))
        render(<ShopFunnel client={{getJourneyFunnel}}/>)
        expect(await screen.findByRole("alert")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Try again"}))
        expect(await screen.findByText("Unknown", {selector: "dd"})).toBeTruthy()
        expect(screen.getAllByText("Unavailable")).toHaveLength(2)
        expect(screen.getByText("0 of 0")).toBeTruthy()
    })

    it("hides mixed totals during a rolling server upgrade", async () => {
        const getJourneyFunnel = async () => new GetJourneyFunnelResponse({sales: {payments: 3, payers: 3}})
        render(<ShopFunnel client={{getJourneyFunnel}}/>)
        expect((await screen.findByRole("alert")).textContent).toContain("cannot separate live")
        expect(screen.queryByText("Payers")).toBeNull()
    })

    it("does not claim zero conversion if real purchases could lack mode evidence", async () => {
        const getJourneyFunnel = async () => new GetJourneyFunnelResponse({
            sales: {excluded: {unknown: 4}, active: {accounts: 7, payers: 0, grossEurCents: 0n}},
        })
        render(<ShopFunnel client={{getJourneyFunnel}}/>)
        expect(await screen.findByText(/Excluded 0 test and 4 unclassified/)).toBeTruthy()
        expect(screen.getByText("Paying conversion").nextSibling?.textContent).toBe("Unavailable")
        expect(screen.getByText("Gross per active").nextSibling?.textContent).toBe("Unavailable")
    })
})
