import {useCallback, useEffect, useRef, useState} from "react";
import {idsSince, unseenAfter} from "../../domain/chatLog.ts";
import {useNewLines} from "@clickplanet/ui/chat/useNewLines.ts";
import {PlaySound} from "../sound/soundPlayer.ts";
import {useRoomLog, UseRoomLogOptions} from "./useRoomLog.ts";
import {useSeenMark} from "./useSeenMark.ts";

export type UseChatRoomOptions = UseRoomLogOptions & {
    seeing: boolean
    playSound?: PlaySound
}

export type ChatRoomState = ReturnType<typeof useChatRoom>

export function useChatRoom({seeing, playSound, ...options}: UseChatRoomOptions) {
    const chat = useRoomLog(options)
    const {messages, announcements, mine, own, seenAtLoad, status} = chat
    const markSeen = useSeenMark(options.backend, seenAtLoad?.kept ? seenAtLoad.until : 0)
    const [seenLater, setSeenLater] = useState(0)
    const seenUntil = seenAtLoad === undefined ? undefined : Math.max(seenAtLoad.until, seenLater)

    const lastHeard = useRef<string | undefined>(undefined)
    const heardAnything = useRef(false)

    useEffect(() => {
        if (status !== 'loading') return
        setSeenLater(0)
    }, [status])

    useEffect(() => {
        // So the next visit has a mark to count from, even if the chat is never opened in this one.
        if (seenAtLoad && !seenAtLoad.kept) markSeen(seenAtLoad.until)
    }, [seenAtLoad, markSeen])

    // The flash and the peek are the shared chat's.
    const {flashing, toast} = useNewLines({
        messages, loading: status === 'loading', ready: status === 'ready', seeing, seenUntil, sent: mine, own,
    })

    const onSeen = useCallback((at: number) => {
        setSeenLater(current => Math.max(current, at))
        markSeen(at)
    }, [markSeen])

    const unread = seenUntil === undefined || status !== 'ready' ? 0 : unseenAfter(messages, announcements, seenUntil, own)

    useEffect(() => {
        const last = messages[messages.length - 1]?.id

        if (status !== 'ready' || !heardAnything.current) {
            heardAnything.current = status === 'ready' && messages.length > 0
            lastHeard.current = last
            return
        }

        const fresh = messages.slice(messages.length - idsSince(messages, lastHeard.current).length)
        lastHeard.current = last

        // By account too: an own message's broadcast can land before `mine` holds its id.
        if (fresh.some(message => !own(message))) playSound?.('chat')
    }, [status, messages, own, playSound])

    return {...chat, seenUntil, onSeen, unread, flashing, toast}
}
