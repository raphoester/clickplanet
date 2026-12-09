import {type CSSProperties, useCallback, useEffect, useMemo, useRef, useState} from "react"
import {useEdge} from "@clickplanet/ui/useEdge.ts"
import ChatComposer, {type ChatComposerWords} from "@clickplanet/ui/chat/ChatComposer.tsx"
import ChatLog, {type ChatAuthor, type ChatLogWords} from "@clickplanet/ui/chat/ChatLog.tsx"
import ChatToast from "@clickplanet/ui/chat/ChatToast.tsx"
import {addMessages, newestAt, unseenAfter, withRemoved} from "@clickplanet/ui/chat/chatLog.ts"
import {useNewLines} from "@clickplanet/ui/chat/useNewLines.ts"
import {ChevronIcon, CloseIcon} from "@clickplanet/ui/icons.tsx"
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts"
import type {Backends, ChatSendFailure} from "../../backends/backends.ts"
import {MAX_TEXT_LENGTH} from "../../domain/chatLog.ts"
import {useWide} from "../useWide.ts"
import {type ChatLine, lineOf} from "./chatLine.ts"
import "./Chat.css"

// ClickPlanet's words for a refused message (apps/frontend, chat.failure.*), and one for a guest with no seat.
const FAILURES: Record<ChatSendFailure, string> = {
    "rate-limited": "You're sending messages too fast. Give it a few seconds.",
    rejected: "That message was refused.",
    "not-seated": "Take a seat in this room to chat.",
    failed: "The message could not be sent. Try again.",
}

const CLOCK = new Intl.DateTimeFormat(undefined, {hour: "2-digit", minute: "2-digit"})

// ClickPlanet's words for the log and the composer (apps/frontend, chat.*), in English: this page has one language.
const LOG_WORDS: ChatLogWords = {
    loading: "Loading the chat…",
    empty: "Nobody has said anything yet. Go on.",
    unread: "Unread",
    newMessages: "New messages",
    removed: "This message has been deleted",
    gif: "GIF",
    reply: "Reply",
    replyTo: (name) => `Reply to ${name}`,
    report: "Report",
    reported: "Reported",
    reportFrom: (name) => `Report this message from ${name}`,
    clock: (at) => CLOCK.format(at),
    quote: (lead, {hidden, author, text}) => <>{hidden(lead === "inReplyTo" ? "In reply to" : "Replying to")} {author} {text}</>,
}

const COMPOSER_WORDS: ChatComposerWords = {
    message: "Message",
    placeholder: "Say something",
    send: "Send",
    cancelReply: "Cancel the reply",
    left: (count) => String(count),
}

// Every sender is a guest, and a guest wears ClickPlanet's grey.
// The badge counts to here, then says "99+": the bar keeps its width.
const UNREAD_SHOWN = 99

const GUEST_STYLE = {"--author-hue": 0, "--author-chroma": 0} as CSSProperties

const NOBODY: ChatAuthor = {name: "", links: false, gone: true, style: GUEST_STYLE}

export type ChatProps = {
    backends: Backends
    matchId: string
    // You have a seat in the room, in its match or its result, and were not kicked: you post.
    canPost: boolean
    // Your name in the room, shown under the field.
    name?: string
    // You own the room: a kick on each other guest's message.
    owner: boolean
    onKick: (guest: string) => void
    // The room's lobby shows: on a wide screen the chat fills its left column, under the room's link.
    lobby?: boolean
    // The owner's Room panel shows: on a phone the chat folds, as both cover the bottom of the screen.
    folded?: boolean
    // The chat unfolded on a phone: the Room panel closes.
    onUnfold?: () => void
}

// The room's chat: ClickPlanet's log, composer and peek (packages/ui/src/chat), wired to this game's one room. This
// file holds only what is this game's: the room's stream, the fold, Report and the owner's Kick.
export function Chat({backends, matchId, canPost, name, owner, onKick, lobby = false, folded = false, onUnfold}: ChatProps) {
    const wide = useWide()
    const visible = usePageVisible()
    const [lines, setLines] = useState<ChatLine[]>([])
    const [loading, setLoading] = useState(true)
    const [open, setOpen] = useState(wide)
    // Until when this guest saw the chat. The server keeps no mark: a visit starts with everything read.
    const [seenUntil, setSeenUntil] = useState<number>()
    const [failure, setFailure] = useState<ChatSendFailure>()
    const [reported, setReported] = useState<ReadonlySet<string>>(new Set())
    const [kicking, setKicking] = useState<string>()
    const watchingEmpty = useRef(false)
    // The folded bar on a phone tells the page where it ends: the match's dock starts there, whatever the badge counts.
    const [panel, setPanel] = useState<HTMLElement | null>(null)
    useEdge(open || wide ? null : panel, "--chat-bar-end", "right")

    useEffect(() => {
        if (folded && !wide) setOpen(false)
    }, [folded, wide])

    useEffect(() => {
        setLines([])
        setLoading(true)
        setSeenUntil(undefined)
        let cancelled = false
        const readHistory = () => {
            backends.chatHistory(matchId)
                .then((history) => {
                    if (cancelled) return
                    const read = history.map(lineOf)
                    setLines((log) => addMessages(log, read))
                    // A room nobody spoke in yet: what is said from now on is new.
                    setSeenUntil((seen) => seen ?? newestAt(read, []) ?? Date.now())
                    setLoading(false)
                })
                .catch((e: unknown) => console.error("the chat's history was not read", e))
        }
        readHistory()
        const stop = backends.listenChat(matchId, (message) => {
            const line = lineOf(message)
            // The first line of an empty chat, said while this guest looks at it, is read: no Unread line over it.
            if (watchingEmpty.current) setSeenUntil((seen) => Math.max(seen ?? 0, line.sentAt))
            setLines((log) => addMessages(log, [line]))
        }, readHistory, (id) => {
            // As on ClickPlanet: it keeps its place and reads "This message has been deleted", until the next load.
            setLines((log) => withRemoved(log, id))
        })
        return () => {
            cancelled = true
            stop()
        }
    }, [backends, matchId])

    const own = useCallback((line: ChatLine) => line.mine, [])
    const sent = useMemo(() => new Set(lines.filter(own).map((line) => line.id)), [lines, own])
    const names = useMemo(() => new Map(lines.map((line) => [line.guest, line.name])), [lines])
    const author = (guest: string): ChatAuthor => {
        const name = names.get(guest)
        // A guest's address stays text, as on ClickPlanet: a guest costs nothing to make, and everyone here is one.
        return name === undefined ? NOBODY : {name, links: false, style: GUEST_STYLE}
    }

    const seeing = open && visible
    watchingEmpty.current = seeing && !loading && lines.length === 0
    const {flashing, toast} = useNewLines({messages: lines, loading, ready: !loading, seeing, seenUntil, sent, own})
    const unread = seenUntil === undefined || loading ? 0 : unseenAfter(lines, [], seenUntil, own)
    const onSeen = useCallback((at: number) => setSeenUntil((seen) => Math.max(seen ?? 0, at)), [])

    const unfold = () => {
        if (!wide) onUnfold?.()
        setOpen(true)
    }

    const send = async (text: string): Promise<boolean> => {
        const sending = await backends.sendMessage(matchId, text)
        if (sending.kind === "refused") {
            setFailure(sending.failure)
            return false
        }
        setFailure(undefined)
        setLines((log) => addMessages(log, [lineOf(sending.message)]))
        return true
    }

    const report = (line: ChatLine) => {
        setReported((before) => new Set(before).add(line.id))
        backends.reportMessage(line.id).catch((e: unknown) => {
            console.error("the message was not reported", e)
            setReported((before) => {
                const after = new Set(before)
                after.delete(line.id)
                return after
            })
        })
    }

    return <>
        <section className={`chat panel${open ? " chat-open" : ""}${lobby ? " chat-lobby" : ""}`} aria-label="Chat" ref={setPanel}>
            <button type="button" className="chat-head" aria-expanded={open} onClick={() => open ? setOpen(false) : unfold()}>
                Chat
                {unread > 0 && !open && (
                    <span className="chat-unread" key={unread} aria-label={`${unread} new messages`}>
                        {unread > UNREAD_SHOWN ? `${UNREAD_SHOWN}+` : unread}
                    </span>
                )}
                <span className="chat-chevron"><ChevronIcon/></span>
            </button>
            {open && <div className="chat-body">
                <ChatLog
                    messages={lines}
                    loading={loading}
                    words={LOG_WORDS}
                    author={author}
                    flashing={flashing}
                    seenUntil={seenUntil}
                    onSeen={onSeen}
                    watching={visible}
                    own={own}
                    onReport={report}
                    reported={reported}
                    actions={(line) => owner && !line.mine && (
                        <button
                            type="button"
                            className="chat-action-add"
                            aria-label={`Kick ${line.name} from the room`}
                            aria-expanded={kicking === line.id}
                            title="Kick"
                            onClick={() => setKicking(kicking === line.id ? undefined : line.id)}
                        >
                            <CloseIcon size={14}/>
                        </button>
                    )}
                    under={(line) => kicking === line.id && (
                        <div className="chat-kick" role="group" aria-label={`Kick ${line.name}?`}>
                            <span>Kick {line.name} from this room?</span>
                            <button type="button" className="chat-action chat-action-danger" onClick={() => onKick(line.guest)}>
                                Kick
                            </button>
                            <button type="button" className="chat-action" onClick={() => setKicking(undefined)}>Cancel</button>
                        </div>
                    )}
                />
                {canPost
                    ? <ChatComposer
                        maxLength={MAX_TEXT_LENGTH}
                        words={COMPOSER_WORDS}
                        identity={name === undefined ? undefined : {text: `as ${name}`}}
                        notice={failure && FAILURES[failure]}
                        onSend={send}
                    />
                    : <p className="chat-notice">{FAILURES["not-seated"]}</p>}
            </div>}
        </section>
        {toast !== undefined && !open && !wide && (
            <ChatToast
                key={toast.id}
                author={author(toast.guest)}
                text={toast.text}
                label={`Open the chat: ${toast.name}, ${toast.text}`}
                onOpen={unfold}
            />
        )}
    </>
}
