import {PlayerInfo, PlayerInfoBackend, PlayerReader} from "./player.ts"
import {NO_PROGRESS, ProgressReader} from "./progression.ts"

export class PlayerCards implements PlayerInfoBackend {
    constructor(
        private readonly players: PlayerReader,
        private readonly progression: ProgressReader,
    ) {
    }

    public async playerInfo(accountId: string, fresh = false): Promise<PlayerInfo | undefined> {
        const [player, progress] = await Promise.all([
            this.players.player(accountId),
            fresh ? this.progression.progress(accountId, true) : this.progression.progress(accountId),
        ])
        if (!player) return undefined
        if (player.guest) return {...player, ...NO_PROGRESS}
        return {...player, ...(progress ?? NO_PROGRESS)}
    }
}
