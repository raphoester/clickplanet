import {describe, expect, it} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {SaveRulesRequest} from "../gen/grpc/coins/v1/admin_pb.ts"
import {MissionCoins, Rules} from "../gen/grpc/coins/v1/rules_pb.ts"
import {BonusKind} from "../gen/grpc/planet/v1/planet_pb.ts"
import {
    changesOf, CHARGES, draftOf, flawOf, ITEMS, KINDS, OfferDraft, offerChangesOf, offerFlawOf, offersOf, rulesOf, saveRules, selectItem,
} from "./coinRules.ts"

const played = () => new FakeAdmin().coinRules

const BOMB: OfferDraft = {item: {case: "charges", kind: BonusKind.BOMB}, quantity: "1", price: "50"}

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
        expect(rulesOf(draft, offersOf(played()), played().flagTime).equals(played())).toBe(true)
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

        await saveRules(admin.coins, {...draftOf(played()), answerQuizzes: {coins: "20", per: "1"}}, offersOf(played()),
            played().flagTime)

        const [asked] = admin.askedFor("saveCoinRules") as SaveRulesRequest[]
        expect(asked.rules?.missions?.answerQuizzes?.coins).toBe(20)
        expect(asked.rules?.missions?.takeFor?.per).toBe(10)
        expect(admin.coinRules.missions?.answerQuizzes?.coins).toBe(20)
        expect(asked.rules?.offers).toEqual(played().offers)
        expect(asked.rules?.flagTime?.equals(played().flagTime), "the flag time on sale is kept as read").toBe(true)
    })

    it("names every kind of charge planet has", () => {
        const kinds = Object.values(BonusKind).filter(kind => typeof kind === "number" && kind !== BonusKind.UNSPECIFIED)

        expect(CHARGES.map(charge => charge.kind).sort()).toEqual([...kinds].sort())
        expect(ITEMS.map(choice => choice.label)).toEqual([
            ...CHARGES.map(charge => charge.label), "Streak freeze", "Shield capacity", "Spread click capacity",
            "Enclosure capacity", "Refill capacity", "Virus capacity", "Trap capacity", "Bomb capacity", "Mine capacity",
            "Rally capacity",
        ])
    })

    it("edits the offers as they are, in their order", () => {
        const offers = offersOf(played())

        expect(offers[4]).toEqual({item: {case: "charges", kind: BonusKind.BOMB}, quantity: "1", price: "50"})
        expect(offers[9]).toEqual({item: {case: "streakFreezes"}, quantity: "1", price: "100"})
        expect(offers[10]).toEqual({item: {case: "capacity", kind: BonusKind.SHIELDS}, quantity: "1", price: "150"})
        expect(offers[12]).toEqual({item: {case: "capacity", kind: BonusKind.SHIELDS}, quantity: "3", price: "600"})
        expect(offers[14]).toEqual({item: {case: "capacity", kind: BonusKind.SPREAD_CLICKS}, quantity: "2", price: "600"})
        expect(offerFlawOf(offers)).toBeUndefined()
        expect(offerFlawOf([{...BOMB, quantity: "0"}])).toBe("Offer 1 · Quantity: a whole number above 0.")
        expect(offerFlawOf([{...BOMB, price: ""}])).toBe("Offer 1 · Price: a whole number above 0.")
    })

    it("starts each additional storage offer at its initial level and price", () => {
        const initial = [
            [BonusKind.ENCLOSE_CLICKS, "300"], [BonusKind.REFILL, "1500"], [BonusKind.VIRUS, "1200"],
            [BonusKind.TRAP, "300"], [BonusKind.BOMB, "1200"], [BonusKind.MINE, "300"], [BonusKind.RALLY, "300"],
        ] as const
        const added = initial.map(([kind, price]) => ({item: {case: "capacity", kind}, quantity: "1", price}))
        expect(offersOf(played()).slice(15)).toEqual(added)
        expect(initial.map(([kind]) => selectItem(`capacity:${kind}`))).toEqual(added)
    })

    it("allows one offer per kind and level, including when a lower level goes off sale", () => {
        const [shield, , shield3, spread] = offersOf(played()).slice(10)

        expect(offerFlawOf([shield, shield3, {...spread, price: "900"}])).toBeUndefined()
        expect(offerFlawOf([shield, {...shield, price: "200"}])).toBe("Offer 2 repeats a permanent upgrade.")
        for (const quantity of ["0", "1.5", "4"]) {
            expect(offerFlawOf([{...shield, quantity}])).toBe("Offer 1 has an unsupported capacity upgrade.")
        }
        expect(offerFlawOf([{...spread, item: {case: "capacity", kind: BonusKind.UNSPECIFIED}}]))
            .toBe("Offer 1 has an unsupported capacity upgrade.")
    })

    it("leaves out an offer of no item", () => {
        expect(offersOf(Rules.fromJson({offers: [{price: "5"}, {streakFreezes: {quantity: 2}, price: "150"}]}))).toEqual([
            {item: {case: "streakFreezes"}, quantity: "2", price: "150"},
        ])
    })

    it("sends a streak freeze's offer as one", () => {
        const rules = rulesOf(draftOf(played()), [BOMB, {item: {case: "streakFreezes"}, quantity: "1", price: " 120 "}], undefined)

        expect(rules.toJson()).toMatchObject({offers: [
            {charges: {kind: "BONUS_KIND_BOMB", quantity: 1}, price: "50"},
            {streakFreezes: {quantity: 1}, price: "120"},
        ]})
    })

    it("says the offers changed, before and after", () => {
        const kept = offersOf(played()).slice(0, 2)

        expect(offerChangesOf(kept, kept)).toEqual([])
        expect(offerChangesOf(kept, [kept[0], {item: {case: "streakFreezes"}, quantity: "1", price: "100"}])).toEqual([{
            label: "Offers",
            before: "1 × Refill for 25 coins; 4 × Spread clicks for 25 coins",
            after: "1 × Refill for 25 coins; 1 × Streak freeze for 100 coins",
        }])
        expect(offerChangesOf(kept, [kept[0]])).toEqual([{
            label: "Offers",
            before: "1 × Refill for 25 coins; 4 × Spread clicks for 25 coins",
            after: "1 × Refill for 25 coins",
        }])
    })
})
