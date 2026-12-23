import {Code, ConnectError, createPromiseClient} from "@connectrpc/connect"
import {clientTransport} from "../src/backends/clientTransport.ts"
import {NoSession, SESSION_HEADER, type SessionProvider} from "../src/backends/session.ts"
import {
    localTokenStore,
    newAuthServiceClient,
    SessionClient,
    turnstileAttester,
} from "../src/backends/turnstileSession.ts"
import {RehearsalService} from "../src/gen/grpc/void/v1/void_connect.ts"
import type {VoidFront} from "../src/gen/grpc/void/v1/void_pb.ts"
import type {Cell, Scene} from "./engine"

type Contact = {id: number; born: number}
type FrameHit = NonNullable<Scene["Hits"]>[number]
export type Update = {state: VoidFront; scene: Scene}
export type Link = ReturnType<typeof connection>

// There is deliberately no admin client in the player build. The practice
// address and public site key are build settings, never read from a link.
export function connection(api: string, sitekey: string) {
    const config = {baseUrl: api || location.origin, timeoutMs: 3500}
    const session: SessionProvider = sitekey
        ? new SessionClient(newAuthServiceClient(config), turnstileAttester(sitekey, "session"), {
              store: localTokenStore(),
          })
        : new NoSession()
    const client = createPromiseClient(RehearsalService, clientTransport(config, "post"))
    async function authenticated<T>(send: (headers: Record<string, string>) => Promise<T>): Promise<T> {
        for (let attempt = 0; ; attempt++) {
            const token = await session.token()
            try {
                return await send(token ? {[SESSION_HEADER]: token} : {})
            } catch (error) {
                if (!sitekey || attempt > 0 || ConnectError.from(error).code !== Code.Unauthenticated) throw error
                session.invalidate()
            }
        }
    }
    return {
        read: (invitation: string, seen: number) =>
            authenticated(headers => client.getVoidFront({invitation, seen}, {headers})),
        hit: (invitation: string, board: string, target: Contact, number: number) =>
            authenticated(headers =>
                client.strikeVoid({invitation, board, tileId: target.id, born: target.born, number}, {headers})
            ),
    }
}

// One numbered spend at a time. Never replay a tap after an uncertain
// response, and never turn a stale tap into a strike at a newer growth.
export class Practice {
    private current?: Update
    private pending: Contact[] = []
    private striking = false
    private reading = false
    private interrupted = false
    private over = false

    constructor(
        private readonly api: Link,
        private readonly key: string,
        private readonly board: string,
        private readonly origin: number,
        private readonly show: (update: Update) => void,
        private readonly warning: (message: string, closed: boolean) => void
    ) {}

    get ended() {
        return this.over
    }

    async poll() {
        if (this.over || this.reading) return
        this.reading = true
        const seen = this.current?.state.version ?? 0
        try {
            const res = await this.api.read(this.key, seen)
            this.receive(res.front)
        } catch (error) {
            // A newer hit receipt already supersedes an older failed read.
            if ((this.current?.state.version ?? 0) === seen) this.error(error)
        } finally {
            this.reading = false
        }
    }

    async strike(tile: Cell) {
        if (
            this.over ||
            this.interrupted ||
            !tile.Open ||
            !this.current ||
            this.current.state.paused ||
            this.pending.length >= 6
        )
            return
        this.pending.push({id: tile.ID, born: tile.Born})
        if (this.striking) return
        this.striking = true
        try {
            while (this.pending.length && this.current) {
                const target = this.pending.shift()!
                const {scene, state} = this.current
                if (state.paused || state.balanceTenths < 10) break
                const c = scene.Cells.find(c => c.ID === target.id)
                if (!c?.Open || c.Born !== target.born) continue
                const res = await this.api.hit(this.key, this.board, target, state.strikes + 1)
                const hit = res.accepted
                    ? {Tile: target.id, Freed: res.liberated, Killed: res.killed, You: true}
                    : undefined
                this.receive(res.front, hit)
                if (!res.accepted) break
            }
        } catch (error) {
            this.error(error)
        } finally {
            this.pending = []
            this.striking = false
        }
    }

    private error(error: unknown) {
        if (this.over) return
        this.interrupted = true
        this.pending = []
        const code = ConnectError.from(error).code
        if (code === Code.NotFound || code === Code.ResourceExhausted || code === Code.Unauthenticated) {
            this.over = true
            this.warning(
                code === Code.NotFound
                    ? "Cette invitation n’est plus active."
                    : code === Code.ResourceExhausted
                      ? "La répétition est complète."
                      : "Session requise. Recharge la page.",
                true
            )
        } else this.warning("Connexion interrompue · nouvelle tentative…", false)
    }

    private receive(s?: VoidFront, hit?: FrameHit) {
        if (this.over) return
        if (!s || s.board !== this.board) throw new Error("Wrong practice board")
        const prior = this.current
        if (
            prior &&
            (s.version < prior.state.version || (s.version === prior.state.version && s.ticks < prior.state.ticks))
        )
            return
        this.interrupted = false
        this.over = s.phase !== "eruption" && s.phase !== "combat"
        if (this.over || s.paused) this.pending = []
        if (!s.cells.length && !prior && !this.over) throw new Error("Missing practice map")
        if (!s.cells.length && prior && !this.over) {
            this.current = {state: s, scene: prior.scene}
        } else {
            const scene: Scene = {
                Regulation: {Origin: this.origin, Remaining: s.eruptionLeft, Spore: s.spore, SporeIn: s.sporeInBeats},
                Cells: s.cells.map(c => ({
                    ID: c.tileId,
                    Born: c.born,
                    HP: c.hp,
                    Capacity: c.energyCapacity,
                    Contracting: c.contracting,
                    Core: c.core,
                    Source: c.source,
                    Gestation: c.gestation,
                    Dying: c.dying,
                    Open: c.open,
                })),
                Hearts: s.hearts.map(h => ({
                    ID: h.tileId,
                    Energy: h.energy,
                    Max: h.capacity,
                    Mature: h.mature,
                    Level: h.level,
                })),
                Transfers: s.transfers.map(t => ({Path: t.path, Energy: t.energy})),
                Filaments: s.filaments.map(l => ({From: l.fromTile, To: l.toTile, Remaining: l.remaining})),
                Hits: hit ? [hit] : null,
            }
            this.current = {state: s, scene}
        }
        this.show(this.current)
    }
}
