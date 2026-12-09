import {useEffect, useReducer, useRef, useState} from "react"
import {BUBBLE_MS} from "@clickplanet/ui/Bubble.tsx"
import type {Match} from "../../domain/match.ts"
import {
    changedSetting,
    refusalWords,
    sameSettings,
    type SettingName,
    type Settings,
    settingsOf,
} from "../../domain/roomSettings.ts"
import {type PickMemory, type Saving, sessionPicks, SettingsSaver} from "./settingsSaver.ts"

export type SettingsRefusal = {setting: SettingName, text: string}

// The room's settings as the owner sees them: each pick at once, the room's own once it took or refused it.
export type RoomSettingsView = {
    settings: Settings
    // The seats a nation the owner last asked for: a seat count that cannot hold them does not lose them.
    asked: number
    refusal?: SettingsRefusal
    pick: (settings: Settings, asked: number) => void
}

const SESSION_PICKS = sessionPicks()

export function useRoomSettings(
    match: Match | undefined,
    save: (room: string, settings: Settings) => Promise<Saving>,
    memory: PickMemory = SESSION_PICKS,
): RoomSettingsView | undefined {
    const room = match?.offer === undefined ? undefined : match.id
    const [, redraw] = useReducer((count: number) => count + 1, 0)
    const [refusal, setRefusal] = useState<SettingsRefusal>()
    const [saver, setSaver] = useState<SettingsSaver>()
    const asked = useRef<{room: string, seats: number}>()
    const latest = useRef(match)
    latest.current = match

    useEffect(() => {
        if (room === undefined) return
        const made = new SettingsSaver({
            room,
            save: (settings) => save(room, settings),
            onRefused: (refused, failure) => {
                const shown = latest.current
                if (shown === undefined) return
                setRefusal({setting: changedSetting(settingsOf(shown), refused) ?? "seatCount", text: refusalWords(shown, refused, failure)})
            },
            onChange: redraw,
            memory,
        })
        setSaver(made)
        return () => {
            made.stop()
            setSaver(undefined)
            setRefusal(undefined)
        }
    }, [room, save, memory])

    const served = match === undefined ? undefined : settingsOf(match)
    const {lengthMs, seatCount, seatsPerNation, bots, size, knockOut} = served ?? {}
    useEffect(() => {
        if (lengthMs === undefined || seatCount === undefined || seatsPerNation === undefined || bots === undefined
            || size === undefined || knockOut === undefined) return
        saver?.served({lengthMs, seatCount, seatsPerNation, bots, size, knockOut})
    }, [saver, lengthMs, seatCount, seatsPerNation, bots, size, knockOut])

    useEffect(() => {
        if (refusal === undefined) return
        const timer = window.setTimeout(() => setRefusal(undefined), BUBBLE_MS)
        return () => window.clearTimeout(timer)
    }, [refusal])

    const picked = saver?.picked()
    const shown = picked?.settings ?? served
    if (match === undefined || shown === undefined || room === undefined) return undefined
    return {
        settings: shown,
        asked: asked.current?.room === room ? asked.current.seats : picked?.asked ?? shown.seatsPerNation,
        refusal,
        pick: (settings, seats) => {
            asked.current = {room, seats}
            if (sameSettings(settings, shown)) return
            setRefusal(undefined)
            saver?.pick(settings, seats)
        },
    }
}
