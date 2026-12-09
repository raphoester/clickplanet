// A bank of clicks as the server last told it: what it held at readAt (the page's clock), the most it holds, and how
// fast it fills.
export type ClickStock = {
    tokens: number

    capacity: number

    perSecond: number

    readAt: number
}

export function now(): number {
    return performance.now()
}

// A trap may leave the bank in debt, down to minus one bank: the refill pays it back first.
export function tokensAt(budget: ClickStock, at: number): number {
    const elapsed = Math.max(0, at - budget.readAt) / 1000
    const refilled = budget.tokens + elapsed * budget.perSecond

    return Math.max(-budget.capacity, Math.min(budget.capacity, refilled))
}

// The bank with the clicks in flight taken off it, as the page counts them until the server answers each: fast taps
// then stop at the last click held, and none is sent to be refused.
export function withInFlight<Stock extends ClickStock>(budget: Stock, inFlight: number): Stock {
    return inFlight === 0 ? budget : {...budget, tokens: budget.tokens - inFlight}
}

export function canClick(budget: ClickStock | undefined, at: number, cost = 1): boolean {
    return budget === undefined || tokensAt(budget, at) >= cost
}

// The bank still fills: what it shows moves with the clock.
export function refilling(budget: ClickStock, at: number): boolean {
    return budget.perSecond > 0 && tokensAt(budget, at) < budget.capacity
}

export function nextClickProgress(budget: ClickStock, at: number): number {
    const tokens = tokensAt(budget, at)
    if (tokens >= budget.capacity) return 1
    if (tokens < 0) return 0

    return tokens - Math.floor(tokens)
}

// In debt, the wait is for the first click the bank allows again.
export function secondsToOneMore(budget: ClickStock, at: number): number | undefined {
    const tokens = tokensAt(budget, at)
    if (tokens >= budget.capacity || budget.perSecond <= 0) return undefined

    return (Math.max(Math.floor(tokens) + 1, 1) - tokens) / budget.perSecond
}
