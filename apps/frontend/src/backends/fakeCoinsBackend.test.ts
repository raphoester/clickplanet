import {describe, expect, it} from "vitest"
import {Mission, MissionSlate} from "./missions.ts"
import {FAKE_COIN_RATES, FakeCoinsBackend} from "./fakeCoinsBackend.ts"

const bank = (paid: boolean): Mission =>
    ({id: "bank", order: {kind: "takeFor", country: "fr", goal: 180, taken: 180}, done: true, paid})
const ground: Mission = {id: "ground", order: {kind: "takeIn", country: "br", goal: 450, taken: 450}, done: true, paid: true}

function following() {
    let tell: (day: MissionSlate) => void = () => {}
    return {
        missions: {follow: (onDay: (day: MissionSlate) => void) => {
            tell = onDay
            return () => {}
        }},
        tell: (...missions: Mission[]) => tell({missions, paused: false}),
    }
}

describe("FakeCoinsBackend", () => {
    it("credits each mission paid once, at its kind's rate", async () => {
        const {missions, tell} = following()
        const coins = new FakeCoinsBackend(missions)

        tell(bank(false))
        expect((await coins.readBalance()).balance).toBe(0)
        tell(bank(true), ground)
        tell(bank(true), ground)

        expect(await coins.readBalance()).toEqual({balance: 18, missionRates: FAKE_COIN_RATES})
    })
})
