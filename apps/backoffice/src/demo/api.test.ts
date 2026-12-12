import {expect, it} from "vitest"
import * as served from "../api.ts"
import {lastMonth} from "../commerce/figures.ts"
import * as demo from "./api.ts"

it("answers every name the page imports from the real api", () => {
    expect(Object.keys(demo).sort()).toEqual(Object.keys(served).sort())
})

it("keeps the simulated sales and exclusions scoped to the sample month and default funnel", async () => {
    const report = await demo.shopAdmin.getCommerceReport({month: lastMonth(new Date())})
    expect(report.excluded).toMatchObject({test: 3, unknown: 2})
    const recent = await demo.shopAdmin.getJourneyFunnel({days: 7})
    expect(recent.sales?.excluded).toMatchObject({test: 1, unknown: 1})
    expect(recent.sales?.active?.accounts).toBe(16)
    const filtered = await demo.shopAdmin.getJourneyFunnel({days: 7, product: "flag"})
    expect(filtered.sales).toBeUndefined()
    expect(filtered.steps).toEqual([])
})
