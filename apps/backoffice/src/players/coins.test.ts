import {describe, expect, it} from "vitest"
import {Purchase} from "../gen/grpc/coins/v1/admin_pb.ts"
import {outcomeOf, purchaseWords} from "./coins.ts"

describe("a purchase's line", () => {
    it("names a streak freeze bought, and the coins back when none was kept", () => {
        const purchase = Purchase.fromJson({
            id: "p2", offer: {streakFreezes: {quantity: 1}, price: "100"}, state: "PURCHASE_STATE_DELIVERED", kept: 0,
            refunded: "100",
        })

        expect(`${purchaseWords(purchase)} · ${outcomeOf(purchase)}`).toBe("1 × Streak freeze for 100 coins · Kept 0, 100 coins back")
    })

    it("names charges bought", () => {
        const purchase = Purchase.fromJson({id: "p1", offer: {charges: {kind: "BONUS_KIND_MINE", quantity: 2}, price: "100"}})

        expect(purchaseWords(purchase)).toBe("2 × Mine for 100 coins")
    })

    it("distinguishes permanent storage from charges, including pending and refunded purchases", () => {
        const offer = {capacity: {kind: "BONUS_KIND_SHIELDS", level: 2}, price: "175"}
        const delivered = Purchase.fromJson({offer, state: "PURCHASE_STATE_DELIVERED", kept: 2})

        expect(purchaseWords(delivered)).toBe("Shield capacity level 2 (permanent) for 175 coins")
        expect(outcomeOf(delivered)).toBe("Upgraded")
        expect(outcomeOf(Purchase.fromJson({offer, state: "PURCHASE_STATE_PAID"}))).toBe("Paid, not granted yet")
        expect(outcomeOf(Purchase.fromJson({offer, state: "PURCHASE_STATE_DELIVERED", refunded: "175"})))
            .toBe("No upgrade, 175 coins back")
    })
})
