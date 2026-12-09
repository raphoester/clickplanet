import * as THREE from "three"
import type {BoardScale} from "@clickplanet/globe/domain/boardScale.ts"
import {choreograph, createEnclosureEffects} from "@clickplanet/globe/enclosureEffect.ts"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import {choreographSpread, createClickEffects} from "@clickplanet/globe/spreadEffect.ts"
import {enclosureWall} from "../../domain/enclosureWall.ts"
import {HeldChanges, type HeldTile, type TileLook, type Truth} from "../../domain/heldChanges.ts"
import type {TileGraph} from "../../domain/tileGraph.ts"

export type ClaimSound = "spread" | "enclose"

// What a spread click or an enclosure took, as the stream tells it: the tile clicked, the claimer's nation as the
// tiles name it, and each tile taken, or struck and kept by its owner, with the shields it has after.
export type TilesClaimed = {
    kind: ClaimSound
    tile: number
    version: number
    owner: number
    takes: readonly {tile: number, owner: number, shields: number}[]
}

export type Claims = {
    readonly object: THREE.Object3D
    play(claim: TilesClaimed, own: boolean, seconds: number, shown: (tile: number) => TileLook, owners: Uint8Array): void
    see(truth: Truth): void
    looks(): Map<number, TileLook>
    // The struck tiles among the ones shown this frame; undefined when none was shown.
    update(seconds: number, camera: THREE.OrthographicCamera, viewportHeight: number, pixelRatio: number): number[] | undefined
    dispose(): void
}

// ClickPlanet's spread and enclosure as the stream tells them, for every seat: the sparks thrown from the tile clicked
// and the green rings, or the gold wall traced, the fill and the gold rings. Each tile changes when its spark lands or
// its mark pops, and the claimer hears ClickPlanet's sound. `graph` is the board's tiles with no bridge.
export function createClaims(
    positions: ArrayLike<number>,
    scale: BoardScale,
    graph: TileGraph,
    playSound: PlaySound<ClaimSound>,
    isHidden: () => boolean = () => document.hidden,
): Claims {
    const spreads = createClickEffects(positions, scale)
    const enclosures = createEnclosureEffects(positions, scale)
    const object = new THREE.Group()
    object.add(spreads.object, enclosures.object)
    const held = new HeldChanges()

    // When each tile's part of the animation plays, in seconds from its start.
    const spreadTimes = (claim: TilesClaimed, tiles: readonly number[]): Map<number, number> => {
        const spread = {tile: claim.tile, spread: tiles}
        spreads.playSpread(spread)
        const times = new Map<number, number>()
        for (const spark of choreographSpread(spread, positions, scale).sparks) {
            if (spark.tile !== undefined) times.set(spark.tile, spark.start + spark.travel)
        }
        return times
    }
    const enclosureTimes = (claim: TilesClaimed, tiles: readonly number[], owners: Uint8Array): Map<number, number> => {
        const enclosure = {closingTile: claim.tile, wall: enclosureWall(graph, claim.tile, tiles, claim.owner, owners), filled: tiles}
        enclosures.play(enclosure)
        const times = new Map<number, number>()
        for (const mark of choreograph(enclosure, positions).marks) {
            if (mark.role === "filled") times.set(mark.tile, mark.start)
        }
        return times
    }

    return {
        object,
        play(claim, own, seconds, shown, owners) {
            const takes = claim.takes.filter(({tile}) => tile !== claim.tile && tile >= 1 && tile * 3 <= positions.length)
            if (takes.length === 0 && claim.kind === "enclose") return
            if (own) playSound(claim.kind)
            // A hidden tab draws no frames: there the tiles change at once.
            if (isHidden()) return
            const tiles = takes.map(({tile}) => tile)
            const times = claim.kind === "spread" ? spreadTimes(claim, tiles) : enclosureTimes(claim, tiles, owners)
            held.hold(claim.version, takes.map(({tile, owner, shields}): HeldTile => {
                const at = seconds + (times.get(tile) ?? 0)
                return owner === claim.owner ? {tile, at, owner, shields} : {tile, at, shields}
            }), shown)
        },
        see: (truth) => held.see(truth),
        looks: () => held.looks(),
        update(seconds, camera, viewportHeight, pixelRatio) {
            spreads.update(seconds, camera, viewportHeight, pixelRatio)
            enclosures.update(seconds, camera, viewportHeight, pixelRatio)
            return held.land(seconds)
        },
        dispose() {
            spreads.dispose()
            enclosures.dispose()
        },
    }
}
