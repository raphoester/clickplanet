import type {Clash} from "../../backends/clashes.ts"
import type {ClashStage} from "../viewer/globe.ts"
import type {Payoff} from "../viewer/clashPayoff.ts"
import {type BattleResult, myClash, type ClashesState} from "./clashesStore.ts"
import type {BetPreview, Draft} from "./clashDoor.ts"

export function stageOf(
    state: Pick<ClashesState, "clashes" | "mine" | "me" | "closed">, draft: Draft | undefined, preview: BetPreview | undefined, country: string,
): ClashStage | undefined {
    const clash = myClash(state)
    if (clash && state.closed[clash.id]) return undefined
    if (clash) {
        return {
            province: clash.province,
            bets: clash.players.map(({accountId: account, country, bet, stake}) => account === state.me && preview
                ? {account, country, epicentre: preview.epicentre, count: preview.tiles.length, tiles: preview.tiles}
                : {account, country, epicentre: bet.epicentre, count: bet.count, tiles: stake}),
        }
    }
    if (draft?.province === undefined) return undefined
    return {
        province: draft.province,
        bets: preview && state.me !== undefined
            ? [{account: state.me, country, epicentre: preview.epicentre, count: preview.tiles.length, tiles: preview.tiles}]
            : [],
    }
}

export function sameStage(a: ClashStage | undefined, b: ClashStage | undefined): boolean {
    return JSON.stringify(a) === JSON.stringify(b)
}

export function payoffOf(clash: Clash, result: BattleResult, me: string | undefined): Payoff {
    const winner = result.ranking[0] ?? ""
    const mine = result.outcomes.find((outcome) => outcome.accountId === me)
    const losers = clash.players.filter((player) => player.country !== winner)
    const staked = new Map(losers.flatMap((player) => player.stake.map((tile) => [tile, player] as const)))
    const tiles = result.awards
        ? result.awards.flatMap((award) => award.tiles.flatMap((tile) => {
            const player = staked.get(tile)
            return player ? [{tile, from: player.country, account: player.accountId}] : []
        }))
        : losers.flatMap((player) => player.stake.map((tile) => ({tile, from: player.country, account: player.accountId})))
    return {winner, tiles, delta: mine ? mine.won - mine.lost : 0, me}
}
