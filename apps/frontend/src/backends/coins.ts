import {MissionOrder} from "./missions.ts"

// Coins for every `per` of a mission's goal, floored, as the server counts it. 0 coins: the kind pays XP alone.
export type CoinRate = {
    coins: number
    per: number
}

export type CoinRates = Readonly<Partial<Record<MissionOrder["kind"], CoinRate>>>

// What GetBalance answers the caller.
export type CoinsRead = {
    balance: number
    // What each kind of mission pays in coins.
    missionRates: CoinRates
}

export interface CoinsReader {
    // None until the page holds a session: the read never makes one.
    readBalance(): Promise<CoinsRead | undefined>
}
