import {CoinRate, CoinRates} from "../backends/coins.ts"
import {Mission} from "../backends/missions.ts"

// The server's integer math: the goal times the kind's rate, floored. Unknown with no rate, and none when it pays 0.
export function coinsOf(goal: number, rate: CoinRate | undefined): number | undefined {
    const coins = rate && Math.floor(goal * rate.coins / rate.per)
    return coins ? coins : undefined
}

export function coinsPaid(missions: readonly Mission[], rates: CoinRates): number {
    return missions.reduce((sum, mission) => sum + (coinsOf(mission.order.goal, rates[mission.order.kind]) ?? 0), 0)
}
