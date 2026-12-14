import {CommerceInputs} from "../gen/grpc/shop/v1/admin_pb.ts"

export function lastMonth(now: Date): string {
    return new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth() - 1, 1)).toISOString().slice(0, 7)
}

export function digitsOf(currency: string): number {
    return new Intl.NumberFormat("en", {style: "currency", currency}).resolvedOptions().maximumFractionDigits ?? 2
}

// NumberFormat silently accepts invented three-letter codes. The server validates every write against ISO 4217.
const currencies = new Set(Intl.supportedValuesOf?.("currency"))

export function validCurrency(code: string): boolean {
    return /^[a-z]{3}$/.test(code) && (currencies.size === 0 || currencies.has(code.toUpperCase()))
}

// Keep amounts in minor units through parsing, display and arithmetic.
export function decimal(amount: bigint, places: number): string {
    if (places === 0) return amount.toString()
    const value = (amount < 0n ? -amount : amount).toString().padStart(places + 1, "0")
    return (amount < 0n ? "-" : "") + value.slice(0, -places) + "." + value.slice(-places)
}

export function minor(raw: string, places: number): bigint | undefined {
    if (raw.length > 21 || !/^-?\d+(?:[.,]\d+)?$/.test(raw)) return undefined
    const [whole, fraction = ""] = raw.split(/[.,]/)
    if (fraction.length > places) return undefined
    const amount = BigInt(whole + fraction.padEnd(places, "0"))
    return amount < -100_000_000_000_000n || amount > 100_000_000_000_000n ? undefined : amount
}

export function total(inputs: CommerceInputs): bigint {
    return inputs.costs.reduce((sum, cost) => sum + cost.amount, 0n)
}

export function breakEven(inputs: CommerceInputs, xsollaPayouts = 0n) {
    if (!inputs.costsComplete || inputs.costs.length === 0 || inputs.netSettlement === undefined) return undefined
    const net = inputs.netSettlement + xsollaPayouts
    const costs = total(inputs)
    const coverage = costs === 0n ? undefined : decimal(net * 1000n / costs, 1) + "%"
    return {coverage, balance: net - costs}
}

export type Draft = {costs: {name: string, amount: string}[], complete: boolean, net: string}

export function inputsOf(draft: Draft, places: number, revision: number): CommerceInputs | string {
    const net = minor(draft.net, places)
    if (draft.net !== "" && net === undefined) return "Enter the actual settlement or leave it blank."
    const names = new Set<string>()
    const costs = []
    for (const cost of draft.costs) {
        const name = cost.name.trim()
        if (name === "" || names.has(name.toLowerCase())) return "Give each cost a distinct name."
        names.add(name.toLowerCase())
        const amount = minor(cost.amount, places)
        if (amount === undefined || amount < 0n) return "Enter a non-negative amount for each cost."
        costs.push({name, amount})
    }
    if (draft.complete && costs.length === 0) return "Enter at least one cost, even if it is zero."
    return new CommerceInputs({netSettlement: net, costsComplete: draft.complete, revision, costs})
}
