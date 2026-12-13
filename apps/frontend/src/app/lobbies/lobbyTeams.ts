import type {Lobby, LobbyPlayer} from "../../backends/lobbies.ts"

type Team = {country: string, players: LobbyPlayer[]}

// The lobby's countries, the player's own first, then as they sat down.
export function teamsOf(lobby: Lobby, own: string | undefined): Team[] {
    const teams = new Map<string, LobbyPlayer[]>()
    for (const player of lobby.players) teams.set(player.country, [...teams.get(player.country) ?? [], player])
    return [...teams].map(([country, players]) => ({country, players}))
        .sort((a, b) => Number(b.country === own) - Number(a.country === own))
}
