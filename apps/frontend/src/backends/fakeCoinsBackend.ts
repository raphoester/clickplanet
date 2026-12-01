import {CoinRates, CoinsRead, CoinsReader} from "./coins.ts"
import {MissionsBackend} from "./missions.ts"
import {coinsOf} from "../domain/coins.ts"

// The default rule set's rates, as GetBalance answers them.
export const FAKE_COIN_RATES: CoinRates = {
    takeFor: {coins: 1, per: 10},
    takeFrom: {coins: 1, per: 5},
    takeIn: {coins: 0, per: 1},
    takeFromIn: {coins: 3, per: 5},
    catchBoxes: {coins: 10, per: 1},
    answerQuizzes: {coins: 15, per: 1},
    shieldTiles: {coins: 20, per: 1},
    fortifyTiles: {coins: 1, per: 1},
    bombIn: {coins: 25, per: 1},
}

// Credits each mission the fake missions pay, once, as the server does when missions tell it done.
export class FakeCoinsBackend implements CoinsReader {
    private balance = 0
    private readonly credited = new Set<string>()

    constructor(missions: Pick<MissionsBackend, "follow">) {
        missions.follow((day) => {
            for (const mission of day.missions) {
                if (!mission.paid || this.credited.has(mission.id)) continue
                this.credited.add(mission.id)
                this.balance += coinsOf(mission.order.goal, FAKE_COIN_RATES[mission.order.kind]) ?? 0
            }
        })
    }

    public async readBalance(): Promise<CoinsRead> {
        return {balance: this.balance, missionRates: FAKE_COIN_RATES}
    }
}
