import {type SaveFailure, sameSettings, type Settings} from "../../domain/roomSettings.ts"

export type Saving = {kind: "done"} | {kind: SaveFailure}

// How long a saved pick shows before the stream's state names it, when that state is late or never comes.
export const SETTLE_MS = 3000

// The owner's pick kept through a reload onto another map's board: the reload must not lose a pick it overtook.
export type PickMemory = {
    read(room: string): Pick | undefined
    write(room: string, pick: Pick | undefined): void
}

export type Pick = {settings: Settings, asked: number}

const STORAGE_KEY = "countryclicker-settings-pick"

export function sessionPicks(storage: () => Storage = () => window.sessionStorage): PickMemory {
    return {
        read: (room) => {
            try {
                const kept = JSON.parse(storage().getItem(STORAGE_KEY) ?? "null") as {room: string, pick: Pick} | null
                return kept !== null && kept.room === room ? kept.pick : undefined
            } catch {
                return undefined
            }
        },
        write: (room, pick) => {
            try {
                if (pick === undefined) storage().removeItem(STORAGE_KEY)
                else storage().setItem(STORAGE_KEY, JSON.stringify({room, pick}))
            } catch {
                // No storage: a reload shows the room's own settings.
            }
        },
    }
}

export type SettingsSaverOptions = {
    room: string
    save: (settings: Settings) => Promise<Saving>
    // A pick the room did not take: the settings it showed before show again.
    onRefused: (refused: Settings, failure: SaveFailure) => void
    onChange: () => void
    memory: PickMemory
}

// The owner's picks on their way to the room. A pick shows at once, as ClickPlanet's saved switches do, and stays until
// the room's state names it. One save is in flight at a time and the next carries the newest pick, so two saves never
// race on the wire and the last tap wins, on the page and in the room. A refusal drops the pick.
export class SettingsSaver {
    private wanted?: Pick
    private sending = false
    private settling?: ReturnType<typeof setTimeout>

    constructor(private readonly options: SettingsSaverOptions) {
        const kept = options.memory.read(options.room)
        if (kept === undefined) return
        this.wanted = kept
        void this.send()
    }

    // What the owner picked and the room does not show yet.
    picked(): Pick | undefined {
        return this.wanted
    }

    pick(settings: Settings, asked: number): void {
        this.want({settings, asked})
        this.options.onChange()
        if (!this.sending) void this.send()
    }

    // The room's state, from the stream: it confirms the pick it names.
    served(settings: Settings): void {
        if (this.wanted === undefined || this.sending || !sameSettings(settings, this.wanted.settings)) return
        this.want(undefined)
        this.options.onChange()
    }

    stop(): void {
        clearTimeout(this.settling)
    }

    private want(pick: Pick | undefined): void {
        clearTimeout(this.settling)
        this.wanted = pick
        this.options.memory.write(this.options.room, pick)
    }

    private async send(): Promise<void> {
        const sent = this.wanted
        if (sent === undefined) return
        this.sending = true
        const saving = await this.options.save(sent.settings).catch((e: unknown): Saving => {
            console.error("the room's settings did not go through", e)
            return {kind: "lost"}
        })
        this.sending = false
        if (this.wanted !== sent) return this.send()
        if (saving.kind === "done") {
            this.settling = setTimeout(() => {
                if (this.wanted !== sent) return
                this.want(undefined)
                this.options.onChange()
            }, SETTLE_MS)
            return
        }
        this.want(undefined)
        this.options.onRefused(sent.settings, saving.kind)
        this.options.onChange()
    }
}
