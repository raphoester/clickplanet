import {describe, expect, it} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {SaveRulesRequest} from "../gen/grpc/coins/v1/admin_pb.ts"
import {MissionCoins, Rules} from "../gen/grpc/coins/v1/rules_pb.ts"
import {changesOf, draftOf, flawOf, KINDS, rulesOf, saveRules} from "./coinRules.ts"

const played = () => new FakeAdmin().coinRules

describe("the coin rules", () => {
    it("names every kind of mission the rates have", () => {
        const named = KINDS.map(each => each.kind)

        expect(MissionCoins.fields.list().map(field => field.localName)).toEqual(named)
    })

    it("edits the rates as they are, and sends them back whole", () => {
        const draft = draftOf(played())

        expect(draft.takeFor).toEqual({coins: "1", per: "10"})
        expect(draft.takeIn).toEqual({coins: "0", per: "1"})
        expect(draft.bombIn).toEqual({coins: "25", per: "1"})
        expect(rulesOf(draft).equals(played())).toBe(true)
    })

    it("names the first value left empty or not whole", () => {
        const draft = draftOf(played())

        expect(flawOf(draft)).toBeUndefined()
        expect(flawOf({...draft, catchBoxes: {coins: "10", per: ""}})).toBe("Catch boxes · Per, boxes: a whole number.")
        expect(flawOf({...draft, takeFrom: {coins: "1.5", per: "5"}})).toBe("Take a country's tiles · Coins, 0 is XP only: a whole number.")
    })

    it("says what changes, in the form's order", () => {
        const kept = draftOf(played())
        const draft = {...kept, takeFor: {coins: "1", per: " 5 "}, fortifyTiles: {coins: "2", per: "1"}}

        expect(changesOf(kept, draft)).toEqual([
            {label: "Take tiles for a country · Per, tiles", before: "10", after: "5"},
            {label: "Fortify tiles · Coins, 0 is XP only", before: "1", after: "2"},
        ])
    })

    it("reads a document with a kind missing as 0 coins per 0, for the server to name", () => {
        const draft = draftOf(Rules.fromJson({missions: {takeFor: {coins: 1, per: 10}}}))

        expect(draft.shieldTiles).toEqual({coins: "0", per: "0"})
    })

    it("saves every rate to the coins", async () => {
        const admin = new FakeAdmin()

        await saveRules(admin.coins, {...draftOf(played()), answerQuizzes: {coins: "20", per: "1"}})

        const [asked] = admin.askedFor("saveCoinRules") as SaveRulesRequest[]
        expect(asked.rules?.missions?.answerQuizzes?.coins).toBe(20)
        expect(asked.rules?.missions?.takeFor?.per).toBe(10)
        expect(admin.coinRules.missions?.answerQuizzes?.coins).toBe(20)
    })
})
