import {describe, expect, it} from "vitest"
import {deviceOf} from "./device.ts"

const ANDROID = "Mozilla/5.0 (Linux; Android 14; SM-A546B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36"
const IPHONE = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1"
const MAC = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15"
const WINDOWS = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
const KINDLE = "Mozilla/5.0 (Linux; U; en-us; KFTT Build/IML74K) AppleWebKit/537.36 (KHTML, like Gecko) Silk/3.68 Mobile Safari/537.36"

describe("deviceOf", () => {
    it("reads Android and the iPhone apart", () => {
        expect(deviceOf(ANDROID, 5)).toBe("android")
        expect(deviceOf(IPHONE, 5)).toBe("iphone")
    })

    it("reads a computer as a desktop, and an iPad that says it is a Mac as other", () => {
        expect(deviceOf(WINDOWS, 0)).toBe("desktop")
        expect(deviceOf(MAC, 0)).toBe("desktop")
        expect(deviceOf(MAC, 5)).toBe("other")
    })

    it("reads any other phone as other", () => {
        expect(deviceOf(KINDLE, 5)).toBe("other")
    })
})
