import {afterEach, describe, expect, it, vi} from "vitest"
import {gameClients} from "./clients.ts"
import {SESSION_HEADER} from "./session.ts"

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
        await clients.clicks.getMap({})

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

    it("uses the same connection pool as auth for token-bearing reads, actions, streams and keepalives", async () => {
        const sent: RequestInit[] = []
        vi.stubGlobal("fetch", async (_url: string, init: RequestInit) => {
            sent.push(init)
            if (new Headers(init.headers).get("Content-Type") === "application/connect+proto") {
                // End of stream with an empty JSON trailer.
                return new Response(new Uint8Array([2, 0, 0, 0, 2, 123, 125]), {headers: {"content-type": "application/connect+proto"}})
            }
            return new Response(new Uint8Array(), {headers: {"content-type": "application/proto"}})
        })
        const clients = gameClients({baseUrl: "https://api.test"})
        const options = {headers: {[SESSION_HEADER]: "network-bound"}}
        await clients.auth.resumeSession({})
        await clients.clicks.getAllegiance({}, options)
        await clients.chat.getHistory({flagRoom: "fr"}, options)
        await clients.clicks.click({tileId: 1, countryId: "fr"}, options)
        await clients.missions.getMissions({}, options)
        await clients.keepaliveChat.markSeen({flagRoom: "fr"}, options)
        const events = clients.chat.listenForEvents({flagRoom: "fr"}, options)
        expect((await events[Symbol.asyncIterator]().next()).done).toBe(true)

        expect(sent).toHaveLength(7)
        expect(sent[0].credentials).toBe("include")
        for (const call of sent.slice(1)) {
            expect(call.credentials).toBe(sent[0].credentials)
            expect(new Headers(call.headers).get(SESSION_HEADER)).toBe("network-bound")
        }
        expect(sent[2].method).toBe("GET")
        expect(sent[5].keepalive).toBe(true)
    })
})
