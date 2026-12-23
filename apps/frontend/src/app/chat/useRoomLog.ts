import {useCallback, useEffect, useLayoutEffect, useRef, useState} from 'react';
import {
    ChatAnnouncement,
    ChatBackend,
    ChatBlockedError,
    ChatHistory,
    ChatMessage,
    ChatMessageGoneError,
    ChatMutedError,
    ChatNoSessionError,
    ChatNotInRoomError,
    ChatRateLimitedError,
    ChatRejectedError,
    OutgoingMessage,
    OutgoingReaction,
    RoomAccess,
} from '../../backends/chat.ts';
import {accountSentUnder, addAnnouncements, addMessages, newestAt, withRemoved} from '../../domain/chatLog.ts';
import {useNameplates} from '../nameplates/nameplatesStore.ts';
import {useWorn} from '../cosmetics/wornStore.ts';
import {emoteOf} from './emotes.ts';
import {
    applyReactionsAnswer,
    applyReactionsChange,
    toggledReactions,
    withNewerReactions,
    withReactions,
} from '../../domain/reactions.ts';

export type ChatStatus = 'loading' | 'ready' | 'unavailable'

export type ChatSendFailure =
    'rate-limited' | 'blocked' | 'muted' | 'gifs-muted' | 'rejected' | 'gone' | 'no-session' | 'failed'

export type SeenAtLoad = {
    until: number
    kept: boolean
}

export type UseRoomLogOptions = {
    asleep?: boolean
    backend?: ChatBackend
    accountId?: string
    onLeft?: () => void
}

const NOTHING_SENT: ReadonlySet<string> = new Set()

export function useRoomLog({backend, accountId, onLeft, asleep}: UseRoomLogOptions) {
    const [messages, setMessages] = useState<ChatMessage[]>([])
    const [announcements, setAnnouncements] = useState<ChatAnnouncement[]>([])
    const [status, setStatus] = useState<ChatStatus>(backend ? 'loading' : 'unavailable')
    const [failure, setFailure] = useState<ChatSendFailure | undefined>(undefined)
    const [mutedUntil, setMutedUntil] = useState<number>()
    const [mine, setMine] = useState<ReadonlySet<string>>(NOTHING_SENT)
    const [seenAtLoad, setSeenAtLoad] = useState<SeenAtLoad>()
    const [mayWrite, setMayWrite] = useState(false)
    const [closed, setClosed] = useState(false)

    const ownAccount = accountId ?? accountSentUnder(messages, mine)
    const own = useCallback((message: ChatMessage) =>
        mine.has(message.id) || (ownAccount !== undefined && message.authorAccountId === ownAccount), [mine, ownAccount])

    const me = useRef(ownAccount)
    me.current = ownAccount

    const leaving = useRef(onLeft)
    leaving.current = onLeft
    const room = useRef<AbortController>()
    const leave = useCallback(() => {
        room.current?.abort()
        setStatus('unavailable')
        leaving.current?.()
    }, [])

    // A message shows once its names are read, so none shows a blank name; a read that hangs holds it 2 s at most.
    const receive = useCallback((incoming: ChatMessage[], signal: AbortSignal | undefined, source: 'stream' | 'sent') =>
        useNameplates.getState().whenRead(authorsOf(incoming)).then(() => {
            if (signal?.aborted) return
            if (source === 'stream') {
                const {nameplates} = useNameplates.getState()
                for (const message of incoming) {
                    const emote = emoteOf(message, nameplates[message.authorAccountId])
                    if (emote) useWorn.getState().hintEmote(message.authorAccountId, emote.design)
                }
            }
            setMessages(current => addMessages(current, incoming))
        }), [])

    // Drop the previous room before paint, including when a sleeping tab
    // switches account or allegiance. A late reply cannot reach the new room.
    useLayoutEffect(() => {
        setStatus(backend ? 'loading' : 'unavailable')
        setMessages([])
        setAnnouncements([])
        setMine(NOTHING_SENT)
        setSeenAtLoad(undefined)
        setFailure(undefined)
        setMutedUntil(undefined)
        setMayWrite(false)
        setClosed(false)
        return () => room.current?.abort()
    }, [backend, accountId])

    useEffect(() => {
        if (asleep || !backend) return
        setStatus('loading')

        const abort = new AbortController()
        room.current = abort

        let loaded = false
        let told = 0
        let shut = false
        const apply = (access: RoomAccess) => {
            shut = shut || access.closed
            setClosed(shut)
            setMayWrite(access.mayWrite && !shut)
        }
        const fromHistory = (history: ChatHistory) => ({mayWrite: history.mayWrite === true, closed: history.closed === true})

        // The first successful history may be a catch-up after the phone changed networks.
        const readHistory = (before = told) => backend.getHistory(abort.signal)
            .then(async history => {
                if (abort.signal.aborted) return
                if (told === before) apply(fromHistory(history))
                await useNameplates.getState().whenRead(authorsOf(history.messages))
                if (abort.signal.aborted) return
                setMessages(current => withNewerReactions(addMessages(current, history.messages), history.messages))
                setAnnouncements(current => addAnnouncements(current, history.announcements))
                if (loaded) return
                loaded = true
                setSeenAtLoad(history.seenUntil !== undefined
                    ? {until: history.seenUntil, kept: true}
                    : {until: newestAt(history.messages, history.announcements) ?? 0, kept: false})
                setStatus('ready')
            })
            .catch(e => {
                if (abort.signal.aborted) return
                if (e instanceof ChatNotInRoomError) return leave()
                console.error("The chat history could not be loaded", e)
                if (!loaded) setStatus('unavailable')
            })

        const stopListening = backend.listenForMessages(
            message => void receive([message], abort.signal, 'stream'),
            change => { if (!abort.signal.aborted) setMessages(current => applyReactionsChange(current, change)) },
            announcement => { if (!abort.signal.aborted) setAnnouncements(current => addAnnouncements(current, [announcement])) },
            () => { if (!abort.signal.aborted) void readHistory() },
            messageId => { if (!abort.signal.aborted) setMessages(current => withRemoved(current, messageId)) },
            () => {
                if (!abort.signal.aborted) leave()
            },
            access => {
                if (abort.signal.aborted) return
                told++
                apply(access)
            },
        )

        if (abort.signal.aborted) {
            stopListening()
            return
        }
        abort.signal.addEventListener("abort", stopListening, {once: true})
        void readHistory()

        return () => abort.abort()
    }, [backend, accountId, receive, leave, asleep])

    const send = useCallback(async (message: OutgoingMessage): Promise<ChatSendFailure | undefined> => {
        if (!backend) return 'failed'

        setFailure(undefined)
        const signal = room.current?.signal

        try {
            const sent = await backend.sendMessage(message)
            if (signal?.aborted) return undefined
            setMine(current => new Set(current).add(sent.id))
            void receive([sent], signal, 'sent')
            return undefined
        } catch (e) {
            if (signal?.aborted) return undefined
            console.error("The message could not be sent", e)
            if (e instanceof ChatMutedError) setMutedUntil(e.until)
            if (e instanceof ChatNotInRoomError) leave()
            const failed = failureOf(e)
            setFailure(failed)
            return failed
        }
    }, [backend, receive, leave])

    const react = useCallback(async (reaction: OutgoingReaction) => {
        if (!backend) return
        const signal = room.current?.signal

        const toggle = (on: boolean) => setMessages(current =>
            withReactions(current, reaction.messageId,
                counts => toggledReactions(counts, reaction.reaction, on, me.current)))

        toggle(reaction.on)
        try {
            const answer = await backend.react(reaction)
            if (signal?.aborted) return
            setMessages(current => applyReactionsAnswer(current, answer))
        } catch (e) {
            if (signal?.aborted) return
            console.error("The reaction could not be sent", e)
            toggle(!reaction.on)
            if (e instanceof ChatMutedError) {
                setMutedUntil(e.until)
                setFailure('muted')
            }
            if (e instanceof ChatNotInRoomError) leave()
        }
    }, [backend, leave])

    return {messages, announcements, mine, own, ownAccount, seenAtLoad, status, failure, mutedUntil, mayWrite, closed, send, react}
}

function authorsOf(messages: readonly ChatMessage[]): string[] {
    return messages.flatMap(message => [message.authorAccountId, message.replyTo?.authorAccountId ?? ""])
}

function failureOf(e: unknown): ChatSendFailure {
    if (e instanceof ChatRateLimitedError) return 'rate-limited'
    if (e instanceof ChatMutedError) return e.kind === 'gifs' ? 'gifs-muted' : 'muted'
    if (e instanceof ChatBlockedError) return 'blocked'
    if (e instanceof ChatRejectedError) return 'rejected'
    if (e instanceof ChatMessageGoneError) return 'gone'
    if (e instanceof ChatNoSessionError) return 'no-session'
    return 'failed'
}
