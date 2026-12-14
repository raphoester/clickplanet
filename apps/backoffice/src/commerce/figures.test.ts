import {expect, it} from "vitest"
import {CommerceInputs} from "../gen/grpc/shop/v1/admin_pb.ts"
import {breakEven, decimal, digitsOf, inputsOf, lastMonth, minor} from "./figures.ts"

it("chooses the last closed UTC month across a year boundary", () => {
    expect(lastMonth(new Date("2027-01-01T01:00:00+02:00"))).toBe("2026-11")
    expect(lastMonth(new Date("2027-01-01T00:00:00Z"))).toBe("2026-12")
})

it("keeps minor units exact and rejects rounding, exponents and amounts beyond the limit", () => {
    expect(decimal(9007199254740993n, digitsOf("eur"))).toBe("90071992547409.93")
    expect(decimal(-1n, digitsOf("kwd"))).toBe("-0.001")
    expect(decimal(40n, digitsOf("jpy"))).toBe("40")
    expect(minor("0.1", 0)).toBeUndefined()
    expect(minor("1.234", 3)).toBe(1234n)
    expect(minor("-0,1", 2)).toBe(-10n)
    for (const raw of ["", " ", "2.003", "3e2", "1,000.00", "1.", "1000000000000.01"]) {
        expect(minor(raw, 2)).toBeUndefined()
    }
})

it("needs confirmed costs and explicit net, including zero and losses", () => {
    const input = new CommerceInputs({costs: [{name: "Server", amount: 1000n}]})
    expect(breakEven(input)).toBeUndefined()
    input.netSettlement = 0n
    expect(breakEven(input)).toBeUndefined()
    input.costsComplete = true
    expect(breakEven(input)).toEqual({coverage: "0.0%", balance: -1000n})
    input.netSettlement = -250n
    expect(breakEven(input)).toEqual({coverage: "-25.0%", balance: -1250n})
    input.netSettlement = 1100n
    expect(breakEven(input)).toEqual({coverage: "110.0%", balance: 100n})
    expect(breakEven(input, 250n)).toEqual({coverage: "135.0%", balance: 350n})
    input.costs[0].amount = 0n
    expect(breakEven(input)).toEqual({coverage: undefined, balance: 1100n})
    input.costs = []
    expect(breakEven(input)).toBeUndefined()
})

it("refuses duplicate cost names, negative costs and an empty complete list", () => {
    const cost = {name: "Hosting", amount: "20"}
    for (const costs of [[], [cost, {...cost, name: " hosting "}], [{...cost, amount: "-1"}]]) {
        expect(typeof inputsOf({costs, complete: true, net: ""}, 2, 0)).toBe("string")
    }
})
