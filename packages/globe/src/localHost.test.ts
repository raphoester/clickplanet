import {describe, expect, it} from "vitest"
import {isLocalHost} from "./localHost.ts"

describe("isLocalHost", () => {
    it.each([
        "localhost",
        "LOCALHOST",
        "game.localhost",
        "0.0.0.0",
        "[::1]",
        "[::]",
        "127.0.0.1",
        "127.1.2.3",
        "10.0.0.5",
        "172.16.0.1",
        "172.31.255.255",
        "192.168.1.20",
        "my-mac.local",
    ])("says %s is this machine or its network", (host) => {
        expect(isLocalHost(host)).toBe(true)
    })

    it.each([
        "clickplanet.lol",
        "www.clickplanet.lol",
        "localhost.example.com",
        "127.evil.com",
        "172.15.0.1",
        "172.32.0.1",
        "8.8.8.8",
        "[2001:db8::1]",
    ])("says %s is elsewhere", (host) => {
        expect(isLocalHost(host)).toBe(false)
    })
})
