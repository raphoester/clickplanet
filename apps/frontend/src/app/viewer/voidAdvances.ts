import {pause} from "@clickplanet/net/pause.ts"
import type {MapVersion} from "../../backends/backend.ts"
import type {AdvanceBlock, WorldVoid} from "../../domain/worldVoid.ts"

// A fast second tap may depend on the first tile. Never predict a placement
// (the first tap might only hit a defence), or queue writes across a reconnect.
const EDGE_WAIT_MS = 500

export class VoidAdvances {
    private readonly pending = new Map<number, Promise<void>>()
    private generation = 0

    constructor(private readonly world: WorldVoid) {}

    reset() {
        this.generation++
        this.pending.clear()
    }

    async tap(tile: number, side: MapVersion, near: number[], send: () => Promise<void>): Promise<AdvanceBlock | undefined> {
        let block = this.world.advanceBlock(tile, side, near)
        if (block === "detached") {
            const previous = near.map(id => this.pending.get(id)).find(answer => answer !== undefined)
            if (previous) {
                const generation = this.generation
                const until = performance.now() + EDGE_WAIT_MS
                // Only an already submitted click can be waited on. Further
                // taps cannot build an unconfirmed chain across empty land.
                const settled = await Promise.race([previous.then(() => true, () => false), pause(EDGE_WAIT_MS)])
                if (generation !== this.generation) return
                if (!settled || performance.now() >= until) return "wait"
                block = this.world.advanceBlock(tile, side, near)
            }
        }
        if (block) return block
        const answer = send()
        this.pending.set(tile, answer)
        try {
            await answer
        } finally {
            if (this.pending.get(tile) === answer) this.pending.delete(tile)
        }
    }
}
