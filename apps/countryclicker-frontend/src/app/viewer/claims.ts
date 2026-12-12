import * as THREE from "three"
import type {BoardScale} from "@clickplanet/globe/domain/boardScale.ts"
import {choreograph, createEnclosureEffects} from "@clickplanet/globe/enclosureEffect.ts"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import {choreographSpread, createClickEffects} from "@clickplanet/globe/spreadEffect.ts"
import {createVirusSlime, SLIME_IMPACT} from "@clickplanet/globe/virusSlime.ts"
import {enclosureWall} from "../../domain/enclosureWall.ts"
import {HeldChanges, type HeldTile, type TileLook, type Truth} from "../../domain/heldChanges.ts"
import type {TileGraph} from "../../domain/tileGraph.ts"

export type ClaimSound = "spread" | "enclose"

// What a spread click, an enclosure or a virus's use or tick took, as the stream tells it: the tile clicked, the
// claimer's nation as the tiles name it, and each tile taken, or struck and kept by its owner, with the shields it has
// after. A virus's `infected` is every tile it infects now; `ended`, it left the map.
export type TilesClaimed = {
    kind: ClaimSound | "virus"
    tile: number
    version: number
    owner: number
    takes: readonly {tile: number, owner: number, shields: number}[]
    infected?: readonly number[]
    ended?: boolean
}

export type Claims = {
    readonly object: THREE.Object3D
    play(claim: TilesClaimed, own: boolean, seconds: number, shown: (tile: number) => TileLook, owners: Uint8Array): void
    see(truth: Truth): void
    looks(): ReadonlyMap<number, TileLook>
    // The stream opened again after a gap: no tile waits for an animation any more, the state it sends is the map.
    reset(): void
    // Tiles a virus infects no more, whatever cured them: ClickPlanet's goo bursts on each.
    cured(tiles: readonly number[]): void
    // drawing: an animation is on screen. struck: the struck tiles among the ones shown this frame, undefined when none
    // was shown.
    update(seconds: number, camera: THREE.OrthographicCamera, viewportHeight: number, pixelRatio: number): {drawing: boolean, struck: number[] | undefined}
    // ClickPlanet's: the goo's shaders drawn once at load, with the bomb's.
    prime(): void
    dispose(): void
}

// ClickPlanet's spread and enclosure as the stream tells them, for every seat: the sparks thrown from the tile clicked
// and the green rings, or the gold wall traced, the fill and the gold rings. Each tile changes when its spark lands or
// its mark pops, and the claimer hears ClickPlanet's sound. A virus's use and ticks are ClickPlanet's goo: each tile
// turns when the goo lands on it, SLIME_IMPACT after the event. `graph` is the board's tiles with no bridge, `lift` the
// tiles' virusLift.
export function createClaims(
    positions: ArrayLike<number>,
    scale: BoardScale,
    graph: TileGraph,
    lift: THREE.IUniform<number>,
    playSound: PlaySound<ClaimSound>,
    isHidden: () => boolean = () => document.hidden,
): Claims {
    const spreads = createClickEffects(positions, scale)
    const enclosures = createEnclosureEffects(positions, scale)
    const slime = createVirusSlime(positions, scale, lift)
    const object = new THREE.Group()
    object.add(spreads.object, enclosures.object, slime.object)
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

    // The goo onto each tile the virus took, and against each shield it struck: every tile turns as it lands. A virus
    // that ends on this tick cures the tiles it just took: their goo bursts on landing.
    const infect = (claim: TilesClaimed, seconds: number, shown: (tile: number) => TileLook) => {
        const takes = claim.takes.filter(({tile}) => tile >= 1 && tile * 3 <= positions.length)
        const taken = takes.filter(({owner}) => owner === claim.owner).map(({tile}) => tile)
        slime.spread({taken, struck: takes.filter(({owner}) => owner !== claim.owner)}, claim.infected ?? [])
        if (claim.ended) slime.cure(taken)
        const at = seconds + SLIME_IMPACT
        held.hold(claim.version, takes.map(({tile, owner, shields}): HeldTile =>
            owner === claim.owner ? {tile, at, owner, shields} : {tile, at, shields}), shown)
    }

    return {
        object,
        play(claim, own, seconds, shown, owners) {
            if (claim.kind === "virus") {
                // A hidden tab draws no frames: there the tiles change at once.
                if (!isHidden()) infect(claim, seconds, shown)
                return
            }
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
        reset: () => held.clear(),
        cured: (tiles) => slime.cure(tiles),
        update(seconds, camera, viewportHeight, pixelRatio) {
            const spreading = spreads.update(seconds, camera, viewportHeight, pixelRatio)
            const enclosing = enclosures.update(seconds, camera, viewportHeight, pixelRatio)
            const sliming = slime.update(seconds, camera, viewportHeight, pixelRatio)
            return {drawing: spreading || enclosing || sliming, struck: held.land(seconds)}
        },
        prime: () => slime.prime(),
        dispose() {
            slime.dispose()
            spreads.dispose()
            enclosures.dispose()
        },
    }
}
