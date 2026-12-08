import {FIRST_BOARD} from "@clickplanet/globe/domain/board.ts"
import {LossRecap, LossRecaps} from "./lossRecaps.ts"

const TAKERS = [{flag: "de", tiles: 820}, {flag: "it", tiles: 300}, {flag: "es", tiles: 84}]

// Three flags other than the player's took its land, each at a place of its own on the board.
export class FakeLossRecaps implements LossRecaps {
    constructor(private readonly tiles: () => Promise<number>) {
    }

    public async recap(_since: number, flag: string): Promise<LossRecap | undefined> {
        const count = await this.tiles()
        const takers = TAKERS
            .filter((taker) => taker.flag !== flag)
            .map((taker, i) => ({...taker, tile: Math.floor(count * (i + 1) / 4)}))
        return {tiles: takers.reduce((sum, taker) => sum + taker.tiles, 0) + 37, takers, board: FIRST_BOARD}
    }
}
