import {useCallback, useEffect, useRef, useState} from "react";
import {ChatLogMessage, idsSince} from "./chatLog.ts";

export const FLASH_MS = 1600

export const TOAST_MS = 4000

const NOTHING: ReadonlySet<string> = new Set()

export type UseNewLinesOptions<M extends ChatLogMessage> = {
    messages: M[]
    // The history is being read: nothing is new yet.
    loading: boolean
    // The history is read and the log is live.
    ready: boolean
    // The log is on screen, in front of the player.
    seeing: boolean
    // Until when the player saw the chat. None until it is known: no peek.
    seenUntil: number | undefined
    // The ids this page sent: its own message never flashes.
    sent: ReadonlySet<string>
    own: (message: M) => boolean
}

// Says that a line landed: the lines that light up as they come into view, and the one a closed chat peeks.
export function useNewLines<M extends ChatLogMessage>({messages, loading, ready, seeing, seenUntil, sent, own}: UseNewLinesOptions<M>) {
    const [flashing, setFlashing] = useState<ReadonlySet<string>>(NOTHING)
    const [toast, setToast] = useState<M>()

    const lastShown = useRef<string | undefined>(undefined)
    const shownAnything = useRef(false)
    const newestId = useRef<string | undefined>(undefined)
    const fading = useRef<number[]>([])
    const hiding = useRef<ReturnType<typeof setTimeout>>()

    const flash = useCallback((ids: string[]) => {
        if (ids.length === 0) return

        setFlashing(current => new Set([...current, ...ids]))
        fading.current.push(window.setTimeout(() => setFlashing(current => {
            const rest = new Set(current)
            ids.forEach(id => rest.delete(id))
            return rest
        }), FLASH_MS))
    }, [])

    useEffect(() => () => fading.current.forEach(clearTimeout), [])

    useEffect(() => {
        if (loading) setToast(undefined)
    }, [loading])

    useEffect(() => {
        const last = messages[messages.length - 1]

        if (!ready || !shownAnything.current) {
            shownAnything.current = ready && messages.length > 0
            lastShown.current = last?.id
            return
        }
        if (!seeing) return

        flash(idsSince(messages, lastShown.current).filter(id => !sent.has(id)))
        lastShown.current = last?.id
    }, [ready, messages, seeing, sent, flash])

    useEffect(() => {
        if (seeing) setToast(undefined)
    }, [seeing])

    // The peek's clock starts as the line lands, not a render later.
    useEffect(() => {
        const last = messages[messages.length - 1]
        if (seenUntil === undefined || !last || last.id === newestId.current) return
        newestId.current = last.id

        if (seeing || last.sentAt <= seenUntil || own(last)) return
        setToast(last)
        clearTimeout(hiding.current)
        hiding.current = setTimeout(() => setToast(undefined), TOAST_MS)
    }, [seenUntil, messages, seeing, own])

    useEffect(() => () => clearTimeout(hiding.current), [])

    return {flashing, toast}
}
