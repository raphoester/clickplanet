import type {Clash, ClashPlayer} from "../../backends/clashes.ts"

type Team = {country: string, players: ClashPlayer[]}

// The clash's countries, the player's own first, then as they sat down.
export function teamsOf(clash: Clash, own: string | undefined): Team[] {
    const teams = new Map<string, ClashPlayer[]>()
    for (const player of clash.players) teams.set(player.country, [...teams.get(player.country) ?? [], player])
    return [...teams].map(([country, players]) => ({country, players}))
        .sort((a, b) => Number(b.country === own) - Number(a.country === own))
}
