import type {ClashStage} from "../viewer/globe.ts"
import {myLobby, type LobbiesState} from "./lobbiesStore.ts"
import type {BetPreview, Draft} from "./lobbyDoor.ts"

// What the globe shows of the player's clash: the room's region and every bet, else the form's region and the bet being
// chosen. The player's own bet is the picker's while it shows: its tiles are the ones the player holds.
export function stageOf(state: Pick<LobbiesState, "lobbies" | "mine" | "me">, draft: Draft | undefined, preview: BetPreview | undefined): ClashStage | undefined {
    const lobby = myLobby(state)
    if (lobby) {
        return {
            province: lobby.province,
            bets: lobby.players.map((player) => player.accountId === state.me && preview
                ? {country: player.country, epicentre: preview.epicentre, count: preview.tiles.length, tiles: preview.tiles}
                : {country: player.country, epicentre: player.bet.epicentre, count: player.bet.count}),
        }
    }
    if (draft?.province === undefined) return undefined
    return {
        province: draft.province,
        bets: preview ? [{country: "", epicentre: preview.epicentre, count: preview.tiles.length, tiles: preview.tiles}] : [],
    }
}

export function sameStage(a: ClashStage | undefined, b: ClashStage | undefined): boolean {
    return JSON.stringify(a) === JSON.stringify(b)
}
