import {CSSProperties, Fragment, ReactNode, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState} from "react";
import {ChevronIcon, ReplyIcon, ReportIcon} from "../icons.tsx";
import {truncate} from "../truncate.ts";
import {ChatLogAnnouncement, ChatLogEntry, ChatLogMessage, ChatQuote, fitted, interleave, newestAt, startsGroup} from "./chatLog.ts";
import {messageParts} from "./chatLinks.ts";
import QuoteLine, {QuoteWords} from "./QuoteLine.tsx";
import "./chat.css"

// How the page names an account: the game reads it, the log draws it.
export type ChatAuthor = {
    name: string
    // An address it wrote is a link. Not a guest's: a guest account costs nothing to make.
    links: boolean
    // Nobody to open a card of, or to report: an account gone, or not read yet.
    gone?: boolean
    // The author's color on its line (--author-hue), and on a quote of it.
    style?: CSSProperties
    quoteStyle?: CSSProperties
}

// The log's words, in the page's language.
export type ChatLogWords = QuoteWords & {
    loading: string
    empty: string
    unread: string
    newMessages: string
    reply: string
    replyTo: (name: string) => string
    report: string
    reported: string
    reportFrom: (name: string) => string
    clock: (at: number) => string
}

// The picker one line at a time may hold open: a game's reactions.
export type LinePicking = {
    open: boolean
    set: (open: boolean) => void
}

export type ChatLogProps<M extends ChatLogMessage, A extends ChatLogAnnouncement> = {
    messages: M[]
    announcements?: A[]
    loading: boolean
    words: ChatLogWords
    author: (accountId: string) => ChatAuthor
    flashing?: ReadonlySet<string>
    onReply?: (message: M) => void
    onReport?: (message: M) => void
    reported?: ReadonlySet<string>
    own?: (message: M) => boolean
    seenUntil?: number
    onSeen?: (at: number) => void
    watching?: boolean
    // A press on an author's name. None: the name is plain text.
    onOpenAuthor?: (message: M) => void
    // Before the name on a line's head: the flag.
    lead?: (message: M) => ReactNode
    // Inside the author button. Quotes and actions still use the author's plain name.
    renderAuthor?: (message: M, name: string) => ReactNode
    // After the name: a crown, a title.
    badges?: (message: M) => ReactNode
    // Inside a text balloon only. Return undefined for the usual text and links.
    renderText?: (message: M) => ReactNode
    // The game's own buttons beside a balloon, before Reply and Report.
    actions?: (message: M, picking: LinePicking) => ReactNode
    // Under a balloon: the reactions, a question.
    under?: (message: M, picking: LinePicking) => ReactNode
    // A line nobody sent, as a <li>.
    announcement?: (announcement: A) => ReactNode
}

const AUTHOR_MAX_LENGTH = 16

const GIF_BOX = {width: 200, height: 200}

const PINNED_SLACK_PX = 40

const SEEN_SLACK_PX = 4

const CONTEXT_ABOVE_UNSEEN_PX = 24

const SPOTLIGHT_MS = 1600

const NOTHING_REPORTED: ReadonlySet<string> = new Set()

export default function ChatLog<M extends ChatLogMessage, A extends ChatLogAnnouncement = never>(props: ChatLogProps<M, A>) {
    const scroll = useRef<HTMLDivElement>(null)
    const pinned = useRef(true)
    const placed = useRef(false)
    const reported = useRef(0)
    const [behind, setBehind] = useState(false)
    const [picking, setPicking] = useState<string | undefined>(undefined)
    const [spotlit, setSpotlit] = useState<string | undefined>(undefined)
    const dimming = useRef<number>()
    const reportedIds = props.reported ?? NOTHING_REPORTED
    const shown = useMemo(() => new Set(props.messages.map(message => message.id)), [props.messages])
    const nothing = useRef<A[]>([])
    const announcements = props.announcements ?? nothing.current
    const listed = !props.loading && (props.messages.length > 0 || announcements.length > 0)
    const customText = props.renderText !== undefined
    const newest = newestAt(props.messages, announcements)
    const {words} = props

    // Decided once, as the log opens: it stays put while the player reads down from it.
    const [unseenAfter, setUnseenAfter] = useState<number | null>()
    if (unseenAfter === undefined && listed) {
        const seenUntil = props.seenUntil
        setUnseenAfter(seenUntil !== undefined && newest !== undefined && newest > seenUntil ? seenUntil : null)
    }

    const latest = useRef({onSeen: props.onSeen, watching: props.watching ?? true, seenUntil: props.seenUntil, newest})
    latest.current = {onSeen: props.onSeen, watching: props.watching ?? true, seenUntil: props.seenUntil, newest}

    const look = useCallback(() => {
        const element = scroll.current
        if (!element) return

        const {onSeen, watching, seenUntil, newest} = latest.current
        if (watching) {
            const shown = lastShownAt(element)
            if (shown !== undefined && shown > Math.max(seenUntil ?? 0, reported.current)) {
                reported.current = shown
                onSeen?.(shown)
            }
        }
        const seen = Math.max(seenUntil ?? 0, reported.current)
        setBehind(!pinned.current && newest !== undefined && newest > seen)
    }, [])

    useLayoutEffect(() => {
        const element = scroll.current
        if (!element) return

        if (!placed.current) {
            placed.current = true
            const unseen = element.querySelector<HTMLElement>(".chat-unseen")
            element.scrollTop = unseen
                ? Math.max(0, offsetIn(element, unseen) - CONTEXT_ABOVE_UNSEEN_PX)
                : element.scrollHeight
            pinned.current = distanceToBottom(element) <= PINNED_SLACK_PX
        } else if (pinned.current) {
            element.scrollTop = element.scrollHeight
        }
        look()
    }, [props.messages, announcements, unseenAfter, look])

    useEffect(() => {
        if (props.watching ?? true) look()
    }, [props.watching, look])

    useEffect(() => {
        const element = scroll.current
        if (!element || typeof ResizeObserver === "undefined") return

        const observer = new ResizeObserver(() => {
            if (pinned.current) element.scrollTop = element.scrollHeight
            look()
        })
        observer.observe(element)
        // A game's illustration can arrive after the text it replaces.
        if (customText && element.firstElementChild) observer.observe(element.firstElementChild)
        return () => observer.disconnect()
    }, [listed, look, customText])

    const onScroll = () => {
        const element = scroll.current
        if (!element) return
        pinned.current = distanceToBottom(element) <= PINNED_SLACK_PX
        look()
    }

    const pick = (id: string) => (open: boolean) => setPicking(open ? id : undefined)

    useEffect(() => () => window.clearTimeout(dimming.current), [])

    const jumpTo = (id: string) => {
        const lines = scroll.current?.querySelectorAll<HTMLElement>("[data-message]") ?? []
        const line = [...lines].find(line => line.dataset.message === id)
        if (!line) return

        line.scrollIntoView?.({block: "center"})
        setSpotlit(id)
        window.clearTimeout(dimming.current)
        dimming.current = window.setTimeout(() => setSpotlit(undefined), SPOTLIGHT_MS)
    }

    const jumpToLatest = () => {
        const element = scroll.current
        if (!element) return
        element.scrollTop = element.scrollHeight
        pinned.current = true
        look()
    }

    if (props.loading) {
        return <div className="chat-log chat-log-empty">
            <p>{words.loading}</p>
        </div>
    }

    if (props.messages.length === 0 && announcements.length === 0) {
        return <div className="chat-log chat-log-empty">
            <p>{words.empty}</p>
        </div>
    }

    return <div className="chat-log-shell">
        <div className="chat-log" ref={scroll} onScroll={onScroll}>
            <ul className="chat-messages" aria-live="polite">
                {interleave(props.messages, announcements).map((entry, index, entries) => {
                    const unseen = unseenAfter != null && atOf(entry) > unseenAfter
                        && (index === 0 || atOf(entries[index - 1]) <= unseenAfter)
                    return <Fragment key={entry.kind === "message" ? entry.message.id : entry.announcement.id}>
                        {unseen && <li className="chat-unseen" role="separator">{words.unread}</li>}
                        {entry.kind === "announcement"
                            ? props.announcement?.(entry.announcement)
                            : <MessageLine message={entry.message}
                                           previous={entries[index - 1]}
                                           log={props}
                                           spotlit={spotlit === entry.message.id}
                                           picking={{open: picking === entry.message.id, set: pick(entry.message.id)}}
                                           jumpTo={shown.has(entry.message.replyTo?.messageId ?? "") ? jumpTo : undefined}
                                           onReply={entry.message.removed ? undefined : props.onReply}
                                           onReport={props.own?.(entry.message) ? undefined : props.onReport}
                                           reported={reportedIds.has(entry.message.id)}/>}
                    </Fragment>
                })}
            </ul>
        </div>

        {behind && <button type="button" className="chat-jump" onClick={jumpToLatest}>
            {words.newMessages}
            <ChevronIcon size={14}/>
        </button>}
    </div>
}

type MessageLineProps<M extends ChatLogMessage, A extends ChatLogAnnouncement> = {
    message: M
    previous: ChatLogEntry<M, A> | undefined
    log: ChatLogProps<M, A>
    spotlit: boolean
    picking: LinePicking
    jumpTo?: (id: string) => void
    onReply?: (message: M) => void
    onReport?: (message: M) => void
    reported: boolean
}

function MessageLine<M extends ChatLogMessage, A extends ChatLogAnnouncement>(
    {message, previous, log, spotlit, picking, jumpTo, ...props}: MessageLineProps<M, A>,
) {
    const {words, onOpenAuthor} = log
    const author = log.author(message.authorAccountId)
    const opens = startsGroup(previous?.kind === "message" ? previous.message : undefined, message)
    const name = opens ? truncate(author.name, AUTHOR_MAX_LENGTH, words.locale) : ""
    // Nobody to report once the account is gone.
    const onReport = !author.gone && !message.removed ? props.onReport : undefined

    return <li className={messageClass(log.flashing, message.id, opens, spotlit)}
               style={author.style}
               data-message={message.id}
               data-at={message.sentAt}>
        {opens && <div className="chat-message-head">
            {log.lead?.(message)}
            {onOpenAuthor && !author.gone
                ? <button type="button"
                          className="chat-message-author player-name-button"
                          title={author.name}
                          onClick={() => onOpenAuthor(message)}>
                    {log.renderAuthor?.(message, name) ?? name}
                </button>
                : <span className="chat-message-author">{name}</span>}
            {log.badges?.(message)}
            <time className="chat-message-time"
                  dateTime={new Date(message.sentAt).toISOString()}>
                {words.clock(message.sentAt)}
            </time>
        </div>}

        {message.replyTo && <Quote quote={message.replyTo}
                                   author={log.author(message.replyTo.authorAccountId)}
                                   words={words}
                                   jumpTo={jumpTo}/>}

        <div className="chat-message-line">
            {message.removed
                ? <p className="chat-message-text chat-removed">{words.removed}</p>
                : message.gif
                ? <img className="chat-message-gif"
                       src={message.gif.url}
                       {...fitted(message.gif, GIF_BOX)}
                       alt={words.gif}
                       loading="lazy"
                       decoding="async"/>
                : <p className="chat-message-text">
                    {log.renderText?.(message) ?? messageParts(message, !author.links).map((part, index) => part.kind === "link"
                        ? <a key={index} href={part.href} target="_blank" rel="noopener noreferrer nofollow ugc">{part.text}</a>
                        : <Fragment key={index}>{part.text}</Fragment>)}
                </p>}
            {log.actions?.(message, picking)}
            {props.onReply && <button type="button"
                                      className="chat-reply-add"
                                      aria-label={words.replyTo(author.name)}
                                      title={words.reply}
                                      onClick={() => props.onReply?.(message)}>
                <ReplyIcon/>
            </button>}
            {onReport && (props.reported
                ? <span className="chat-report-add chat-report-done" role="img" aria-label={words.reported} title={words.reported}>
                    <ReportIcon/>
                </span>
                : <button type="button"
                          className="chat-report-add"
                          aria-label={words.reportFrom(author.name)}
                          title={words.report}
                          onClick={() => onReport(message)}>
                    <ReportIcon/>
                </button>)}
        </div>

        {log.under?.(message, picking)}
    </li>
}

type QuoteProps = {
    quote: ChatQuote
    author: ChatAuthor
    words: ChatLogWords
    jumpTo?: (id: string) => void
}

function Quote({quote, author, words, jumpTo}: QuoteProps) {
    const line = <QuoteLine quote={quote} lead="inReplyTo" author={author.name} words={words}/>

    return jumpTo
        ? <button type="button"
                  className="chat-quote"
                  style={author.quoteStyle}
                  onClick={() => jumpTo(quote.messageId)}>
            {line}
        </button>
        : <p className="chat-quote" style={author.quoteStyle}>{line}</p>
}

function messageClass(
    flashing: ReadonlySet<string> | undefined,
    id: string,
    opens: boolean,
    spotlit: boolean,
): string {
    return [
        "chat-message",
        opens ? "chat-message-opens" : "chat-message-cont",
        flashing?.has(id) && "chat-message-new",
        spotlit && "chat-message-spotlit",
    ].filter(Boolean).join(" ")
}

function atOf(entry: ChatLogEntry<ChatLogMessage, ChatLogAnnouncement>): number {
    return entry.kind === "message" ? entry.message.sentAt : entry.announcement.announcedAt
}

function offsetIn(element: HTMLElement, child: HTMLElement): number {
    return child.getBoundingClientRect().top - element.getBoundingClientRect().top + element.scrollTop
}

function distanceToBottom(element: HTMLElement): number {
    return element.scrollHeight - element.scrollTop - element.clientHeight
}

// A line is seen once all of it has been on screen: the newest such line, or nothing.
function lastShownAt(element: HTMLElement): number | undefined {
    const bottom = element.getBoundingClientRect().bottom + SEEN_SLACK_PX
    const lines = element.querySelectorAll<HTMLElement>("[data-at]")
    for (let i = lines.length - 1; i >= 0; i--) {
        if (lines[i].getBoundingClientRect().bottom <= bottom) return Number(lines[i].dataset.at)
    }
    return undefined
}
