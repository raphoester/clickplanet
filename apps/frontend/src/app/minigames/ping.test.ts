import {describe, expect, it} from "vitest"
import {barsOf, keepAliveOnScreen, PingDisplay, PingMeter, pingText, qualityOf} from "./ping.ts"

function heard(meter: PingMeter, startedAt: number, took: number) {
    meter.end(meter.begin(startedAt), "heard", startedAt + took)
}

const numbers = (locale: string) => ({number: (n: number, options?: Intl.NumberFormatOptions) => new Intl.NumberFormat(locale, options).format(n)})

describe("PingMeter", () => {
    it("reads nothing before the first answer", () => {
        const meter = new PingMeter()
        meter.begin(0)
        expect(meter.read(100)).toBeUndefined()
    })

    it("reads the median of the last two seconds of answers", () => {
        const meter = new PingMeter()
        for (const [at, took] of [[0, 40], [100, 42], [200, 300], [300, 44], [400, 41]]) heard(meter, at, took)
        expect(meter.read(500)).toBe(42)
    })

    it("forgets a lone slow answer once fresh ones outnumber it", () => {
        const meter = new PingMeter()
        heard(meter, 0, 2_000)
        expect(meter.read(2_000)).toBe(2_000)
        heard(meter, 3_000, 40)
        expect(meter.read(3_040)).toBe(40)
    })

    it("shows the wait of a call stuck longer than the round trip, as it grows", () => {
        const meter = new PingMeter()
        heard(meter, 0, 40)
        meter.begin(1_000)
        expect(meter.read(1_100)).toBe(40)
        expect(meter.read(1_600)).toBe(600)
        expect(meter.read(1_900)).toBe(900)
        expect(meter.read(2_400)).toBe(1_400)
    })

    it("is normal again within two seconds after a stall", () => {
        const meter = new PingMeter()
        heard(meter, 0, 40)
        const stuck = meter.begin(1_000)
        meter.end(stuck, "heard", 3_000)
        heard(meter, 3_100, 40)
        heard(meter, 4_100, 40)
        expect(meter.read(4_200)).toBe(40)
    })

    it("does not count a refused call as an answer", () => {
        const meter = new PingMeter()
        heard(meter, 0, 40)
        meter.end(meter.begin(100), "refused", 1_500)
        expect(meter.read(1_600)).toBe(40)
    })

    it("shows the wait since the first call lost to the network until an answer comes back", () => {
        const meter = new PingMeter()
        heard(meter, 0, 40)
        meter.end(meter.begin(1_000), "lost", 1_001)
        meter.end(meter.begin(2_000), "lost", 2_001)
        expect(meter.read(1_100)).toBe(40)
        expect(meter.read(2_500)).toBe(1_500)
        heard(meter, 3_000, 40)
        expect(meter.read(3_100)).toBe(40)
    })
})

describe("PingDisplay", () => {
    it("keeps the number until it moves by more than a step", () => {
        const display = new PingDisplay()
        expect(display.update(42)).toBe(42)
        expect(display.update(44)).toBe(42)
        expect(display.update(41)).toBe(42)
        expect(display.update(48)).toBe(48)
        expect(display.update(300)).toBe(300)
        expect(display.update(312)).toBe(300)
        expect(display.update(320)).toBe(320)
    })

    it("keeps the last number while there is no reading", () => {
        const display = new PingDisplay()
        expect(display.update(undefined)).toBeUndefined()
        display.update(42)
        expect(display.update(undefined)).toBe(42)
    })
})

describe("qualityOf", () => {
    it("is good up to 80 ms, fair up to 150 ms, bad above", () => {
        expect([0, 80, 81, 150, 151, 2_000].map(qualityOf)).toEqual(["good", "good", "fair", "fair", "bad", "bad"])
    })
})

describe("barsOf", () => {
    it("lights four bars when good, two when fair, one when bad", () => {
        expect([40, 120, 600].map(barsOf)).toEqual([4, 2, 1])
    })
})

describe("pingText", () => {
    it("writes milliseconds under a second and seconds above", () => {
        expect(pingText(42.4, numbers("en"))).toBe("42 ms")
        expect(pingText(1_234, numbers("en"))).toBe("1.2\u202Fs")
        expect(pingText(1_234, numbers("fr"))).toBe("1,2\u202Fs")
        expect(pingText(1_234, numbers("de"))).toBe("1,2 Sek.")
    })
})

describe("keepAliveOnScreen", () => {
    it("sends the empty call only from a tab on screen", () => {
        let calls = 0
        const pinger = {keepAlive: () => calls++}
        keepAliveOnScreen(pinger, {visibilityState: "hidden"})
        expect(calls).toBe(0)
        keepAliveOnScreen(pinger, {visibilityState: "visible"})
        expect(calls).toBe(1)
    })
})
