import type {ClashStage} from "../viewer/globe.ts"
import {myClash, type ClashesState} from "./clashesStore.ts"
import type {BetPreview, Draft} from "./clashDoor.ts"

// What the globe shows of the player's clash: the room's region and every bet, else the form's region and the bet being
// chosen. The player's own bet is the picker's while it shows: its tiles are the ones the player holds.
export function stageOf(state: Pick<ClashesState, "clashes" | "mine" | "me">, draft: Draft | undefined, preview: BetPreview | undefined): ClashStage | undefined {
    const clash = myClash(state)
    if (clash) {
        return {
            province: clash.province,
            bets: clash.players.map((player) => player.accountId === state.me && preview
                ? {epicentre: preview.epicentre, count: preview.tiles.length, tiles: preview.tiles}
                : {epicentre: player.bet.epicentre, count: player.bet.count, tiles: player.stake}),
        }
    }
    if (draft?.province === undefined) return undefined
    return {
        province: draft.province,
        bets: preview ? [{epicentre: preview.epicentre, count: preview.tiles.length, tiles: preview.tiles}] : [],
    }
}

export function sameStage(a: ClashStage | undefined, b: ClashStage | undefined): boolean {
    return JSON.stringify(a) === JSON.stringify(b)
}
