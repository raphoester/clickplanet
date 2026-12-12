import {afterEach, describe, expect, it, vi} from "vitest"
import {gameClients} from "./clients.ts"

describe("the game's Connect clients", () => {
    afterEach(() => vi.unstubAllGlobals())

    it("keeps credentials, cache revalidation and exit requests on their own transports", async () => {
        const sent: RequestInit[] = []
        vi.stubGlobal("fetch", async (_url: string, init: RequestInit) => {
            sent.push(init)
            return new Response(new Uint8Array(), {headers: {"content-type": "application/proto"}})
        })
        const clients = gameClients({baseUrl: "https://api.test"})
        await clients.auth.createSession({})
        await clients.flags.listFlags({})
        await clients.freshFlags.listFlags({})
        await clients.missions.getMissions({})
        await clients.keepalivePlayer.leave({})
        await clients.player.leave({})

        const [auth, cached, fresh, missions, exit, ordinary] = sent
        expect(auth).toMatchObject({method: "POST", credentials: "include"})
        expect(cached.method).toBe("GET")
        expect(cached.cache).not.toBe("no-cache")
        expect(fresh).toMatchObject({method: "GET", cache: "no-cache"})
        expect(missions.method).toBe("POST")
        expect(exit.keepalive).toBe(true)
        expect(ordinary.keepalive).not.toBe(true)
        for (const call of sent.slice(1)) expect(call.credentials).toBe("same-origin")
    })
})
