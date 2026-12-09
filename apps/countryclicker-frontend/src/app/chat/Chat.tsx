import "./Chat.css"
import {type FormEvent, type KeyboardEvent, useEffect, useLayoutEffect, useRef, useState} from "react"
import {ChevronIcon} from "@clickplanet/ui/icons.tsx"
import type {Backends, ChatSendFailure} from "../../backends/backends.ts"
import {type ChatMessage, countRunes, MAX_TEXT_LENGTH, startsGroup, withMessages} from "../../domain/chatLog.ts"

// ClickPlanet's words for a refused message (apps/frontend, chat.failure.*), and one for a guest with no seat.
const FAILURES: Record<ChatSendFailure, string> = {
    "rate-limited": "You're sending messages too fast. Give it a few seconds.",
    rejected: "That message was refused.",
    "not-seated": "Take a seat in this room to chat.",
    failed: "The message could not be sent. Try again.",
}

const COUNTER_SHOWS_FROM = MAX_TEXT_LENGTH - 40
// Wide enough for the chat beside the room's card: it starts open there, folded on a phone.
const OPENS_FROM = "(min-width: 760px)"
function onWideScreen(): boolean {
    return window.matchMedia?.(OPENS_FROM).matches ?? false
}

const CLOCK = new Intl.DateTimeFormat(undefined, {hour: "2-digit", minute: "2-digit"})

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

// The room's chat: ClickPlanet's log and composer, for one room. Folded on a phone, with the count of messages unread.
export function Chat({backends, matchId, canPost, name, owner, onKick, lobby = false, folded = false, onUnfold}: ChatProps) {
    const [messages, setMessages] = useState<ChatMessage[]>([])
    const [loading, setLoading] = useState(true)
    const [open, setOpen] = useState(onWideScreen)
    const [unread, setUnread] = useState(0)
    const [failure, setFailure] = useState<ChatSendFailure>()
    const [reported, setReported] = useState<ReadonlySet<string>>(new Set())
    const opened = useRef(open)
    opened.current = open

    useEffect(() => {
        if (folded && !onWideScreen()) setOpen(false)
    }, [folded])

    useEffect(() => {
        setMessages([])
        setLoading(true)
        setUnread(0)
        let cancelled = false
        const readHistory = () => {
            backends.chatHistory(matchId)
                .then((history) => {
                    if (cancelled) return
                    setMessages((log) => withMessages(log, history))
                    setLoading(false)
                })
                .catch((e: unknown) => console.error("the chat's history was not read", e))
        }
        readHistory()
        const stop = backends.listenChat(matchId, (message) => {
            setMessages((log) => withMessages(log, [message]))
            if (!opened.current && !message.mine) setUnread((count) => count + 1)
        }, readHistory)
        return () => {
            cancelled = true
            stop()
        }
    }, [backends, matchId])

    const send = async (text: string): Promise<boolean> => {
        const sending = await backends.sendMessage(matchId, text)
        if (sending.kind === "refused") {
            setFailure(sending.failure)
            return false
        }
        setFailure(undefined)
        setMessages((log) => withMessages(log, [sending.message]))
        return true
    }

    const report = (message: ChatMessage) => {
        setReported((before) => new Set(before).add(message.id))
        backends.reportMessage(message.id).catch((e: unknown) => {
            console.error("the message was not reported", e)
            setReported((before) => {
                const after = new Set(before)
                after.delete(message.id)
                return after
            })
        })
    }

    return (
        <section className={`chat panel${open ? " chat-open" : ""}${lobby ? " chat-lobby" : ""}`} aria-label="Chat">
            <button
                type="button"
                className="chat-head"
                aria-expanded={open}
                onClick={() => {
                    if (!open && !onWideScreen()) onUnfold?.()
                    setOpen(!open)
                    setUnread(0)
                }}
            >
                Chat
                {unread > 0 && !open && <span className="chat-unread" aria-label={`${unread} new messages`}>{unread}</span>}
                <span className="chat-chevron"><ChevronIcon/></span>
            </button>
            <div className="chat-body">
                <ChatLog
                    messages={messages}
                    loading={loading}
                    owner={owner}
                    reported={reported}
                    onReport={report}
                    onKick={onKick}
                />
                {canPost
                    ? <ChatComposer name={name} failure={failure} onSend={send}/>
                    : <p className="chat-notice">{FAILURES["not-seated"]}</p>}
            </div>
        </section>
    )
}

type ChatLogProps = {
    messages: ChatMessage[]
    loading: boolean
    owner: boolean
    reported: ReadonlySet<string>
    onReport: (message: ChatMessage) => void
    onKick: (guest: string) => void
}

function ChatLog({messages, loading, owner, reported, onReport, onKick}: ChatLogProps) {
    const scroll = useRef<HTMLDivElement>(null)
    const pinned = useRef(true)

    useLayoutEffect(() => {
        const element = scroll.current
        if (element !== null && pinned.current) element.scrollTop = element.scrollHeight
    }, [messages])

    if (loading) return <div className="chat-log chat-log-empty"><p>Loading the chat…</p></div>
    if (messages.length === 0) return <div className="chat-log chat-log-empty"><p>Nobody has said anything yet. Go on.</p></div>

    return (
        <div
            className="chat-log"
            ref={scroll}
            onScroll={(event) => {
                const element = event.currentTarget
                pinned.current = element.scrollHeight - element.scrollTop - element.clientHeight < 24
            }}
        >
            <ul className="chat-messages" aria-live="polite">
                {messages.map((message, index) => (
                    <MessageLine
                        key={message.id}
                        message={message}
                        opens={startsGroup(messages[index - 1], message)}
                        reported={reported.has(message.id)}
                        onReport={message.mine ? undefined : onReport}
                        onKick={owner && !message.mine ? onKick : undefined}
                    />
                ))}
            </ul>
        </div>
    )
}

type MessageLineProps = {
    message: ChatMessage
    opens: boolean
    reported: boolean
    onReport?: (message: ChatMessage) => void
    onKick?: (guest: string) => void
}

function MessageLine({message, opens, reported, onReport, onKick}: MessageLineProps) {
    const [kicking, setKicking] = useState(false)
    return (
        <li className={`chat-message${opens ? " chat-message-opens" : ""}${message.mine ? " chat-message-mine" : ""}`}>
            {opens && (
                <div className="chat-message-head">
                    <span className="chat-message-author">{message.name}</span>
                    <time className="chat-message-time" dateTime={new Date(message.sentAt).toISOString()}>
                        {CLOCK.format(message.sentAt)}
                    </time>
                </div>
            )}
            <div className="chat-message-line">
                {/* React escapes the text: the server keeps it raw. */}
                <p className="chat-message-text">{message.text}</p>
                {onReport !== undefined && (reported
                    ? <span className="chat-action chat-action-done">Reported</span>
                    : <button
                        type="button"
                        className="chat-action"
                        aria-label={`Report this message from ${message.name}`}
                        onClick={() => onReport(message)}
                    >
                        Report
                    </button>)}
                {onKick !== undefined && !kicking && (
                    <button
                        type="button"
                        className="chat-action"
                        aria-label={`Kick ${message.name} from the room`}
                        onClick={() => setKicking(true)}
                    >
                        Kick
                    </button>
                )}
            </div>
            {onKick !== undefined && kicking && (
                <div className="chat-kick" role="group" aria-label={`Kick ${message.name}?`}>
                    <span>Kick {message.name} from this room?</span>
                    <button type="button" className="chat-action chat-action-danger" onClick={() => onKick(message.guest)}>
                        Kick
                    </button>
                    <button type="button" className="chat-action" onClick={() => setKicking(false)}>Cancel</button>
                </div>
            )}
        </li>
    )
}

type ChatComposerProps = {
    name?: string
    failure?: ChatSendFailure
    onSend: (text: string) => Promise<boolean>
}

// ClickPlanet's composer: Enter sends, the text comes back on a refusal, a counter near the limit.
function ChatComposer({name, failure, onSend}: ChatComposerProps) {
    const [text, setText] = useState("")
    const box = useRef<HTMLTextAreaElement>(null)

    useLayoutEffect(() => {
        const field = box.current
        if (!field) return
        if (field.scrollHeight === 0) {
            field.style.removeProperty("height")
            return
        }
        field.style.height = "auto"
        field.style.height = `${field.scrollHeight + field.offsetHeight - field.clientHeight}px`
    }, [text])

    const submit = async (event: FormEvent) => {
        event.preventDefault()
        const outgoing = text.trim()
        if (outgoing === "" || countRunes(outgoing) > MAX_TEXT_LENGTH) return

        setText("")
        if (!await onSend(outgoing)) {
            setText((current) => current === "" ? outgoing : current)
        }
    }

    // The server drops line breaks, so Enter always sends.
    const sendOnEnter = (event: KeyboardEvent<HTMLTextAreaElement>) => {
        if (event.key !== "Enter" || event.nativeEvent.isComposing) return
        event.preventDefault()
        event.currentTarget.form?.requestSubmit()
    }

    const length = countRunes(text.trim())

    return (
        <form className="chat-composer" onSubmit={(event) => void submit(event)}>
            <div className="chat-composer-row">
                <textarea
                    className="field chat-input"
                    ref={box}
                    rows={1}
                    value={text}
                    autoComplete="off"
                    aria-label="Message"
                    placeholder="Say something"
                    enterKeyHint="send"
                    onKeyDown={sendOnEnter}
                    onChange={(event) => setText(event.target.value.replace(/[\r\n]+/g, " "))}
                />
                <button
                    type="submit"
                    className="button button-action chat-send"
                    disabled={length === 0 || length > MAX_TEXT_LENGTH}
                >
                    Send
                </button>
            </div>
            <div className="chat-composer-foot">
                {name !== undefined && <span className="chat-identity">as {name}</span>}
                {length >= COUNTER_SHOWS_FROM && (
                    <span className={length > MAX_TEXT_LENGTH ? "chat-counter chat-counter-over" : "chat-counter"}>
                        {MAX_TEXT_LENGTH - length}
                    </span>
                )}
            </div>
            {failure !== undefined && <p className="chat-notice" role="alert">{FAILURES[failure]}</p>}
        </form>
    )
}
