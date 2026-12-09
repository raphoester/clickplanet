import {ClickStock} from "@clickplanet/ui/clickBudget.ts"

export {canClick, nextClickProgress, now, refilling, secondsToOneMore, tokensAt, withInFlight} from "@clickplanet/ui/clickBudget.ts"

export type ClickBudget = ClickStock & {
    price?: ClickPrice

    linkedMultiplier?: number

    sharedWith?: SharedBy

    // The rules in force freeze the map: no click is taken.
    frozen?: boolean

    fastStart?: boolean

    // The last click answered took less than a whole click, inside a rally's ring of its flag: what it took, and until when
    // (the page's clock) a ring of that flag is on.
    rally?: {cost: number, until: number}
}

export type SharedBy = "guests" | "network"

export type ClickPrice = {
    slowdown: number

    share: number

    next?: {share: number, slowdown: number}
}

// The bank says the clicks cost less: the last one answered was inside a ring of its flag, and a ring of it is still on.
export function rallied(budget: ClickBudget, at: number): boolean {
    return budget.rally !== undefined && at < budget.rally.until
}

export interface ClickBudgetSource {
    watchClickBudget(callback: (budget: ClickBudget) => void): () => void

    priceFor(countryId: string): void
}
