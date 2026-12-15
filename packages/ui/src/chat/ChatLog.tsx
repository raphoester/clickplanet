import {CSSProperties, Fragment, memo, ReactNode, useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState} from "react";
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
    // The same object while the author stays the same: a line draws again when its author's object changes.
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

// A line draws again only when one of its own props changes: its message, its author's object, its marks, or one of the
// words and render props every line draws with. A game passes those stable (a constant, a useCallback), or each render
// of the log draws all its lines.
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

    const pick = useCallback((id: string, open: boolean) => setPicking(open ? id : undefined), [])

    useEffect(() => () => window.clearTimeout(dimming.current), [])

    const jumpTo = useCallback((id: string) => {
        const lines = scroll.current?.querySelectorAll<HTMLElement>("[data-message]") ?? []
        const line = [...lines].find(line => line.dataset.message === id)
        if (!line) return

        line.scrollIntoView?.({block: "center"})
        setSpotlit(id)
        window.clearTimeout(dimming.current)
        dimming.current = window.setTimeout(() => setSpotlit(undefined), SPOTLIGHT_MS)
    }, [])

    const {onReply, onReport, onOpenAuthor, lead, renderAuthor, badges, renderText, actions, under} = props
    const tools = useMemo<LineTools<M>>(
        () => ({words, onReply, onReport, onOpenAuthor, lead, renderAuthor, badges, renderText, actions, under, pick, jumpTo}),
        [words, onReply, onReport, onOpenAuthor, lead, renderAuthor, badges, renderText, actions, under, pick, jumpTo])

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
                    const unseen = unseenBefore(entries, index, unseenAfter)
                    return <Fragment key={entry.kind === "message" ? entry.message.id : entry.announcement.id}>
                        {unseen && <li className="chat-unseen" role="separator">{words.unread}</li>}
                        {entry.kind === "announcement"
                            ? props.announcement?.(entry.announcement)
                            : <MessageLine message={entry.message}
                                           opens={opensRun(entries, index)}
                                           runsOn={!unseenBefore(entries, index + 1, unseenAfter) && continuesRun(entries, index + 1)}
                                           author={props.author(entry.message.authorAccountId)}
                                           quoted={entry.message.replyTo && props.author(entry.message.replyTo.authorAccountId)}
                                           flashing={props.flashing?.has(entry.message.id) ?? false}
                                           spotlit={spotlit === entry.message.id}
                                           picking={picking === entry.message.id}
                                           jumps={shown.has(entry.message.replyTo?.messageId ?? "")}
                                           own={props.own?.(entry.message) ?? false}
                                           reported={reportedIds.has(entry.message.id)}
                                           tools={tools}/>}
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

// What every line draws with. A new one draws every line again.
type LineTools<M extends ChatLogMessage> = Pick<ChatLogProps<M, never>,
    "words" | "onReply" | "onReport" | "onOpenAuthor" | "lead" | "renderAuthor" | "badges" | "renderText" | "actions" | "under"> & {
    pick: (id: string, open: boolean) => void
    jumpTo: (id: string) => void
}

type MessageLineProps<M extends ChatLogMessage> = {
    message: M
    // The first line of a run by one author: it shows the name.
    opens: boolean
    // The next line goes on with the run: this balloon has no tail. A class, not :has(+ …): with a rule on the next
    // sibling, each line added made the browser restyle the whole log.
    runsOn: boolean
    author: ChatAuthor
    quoted: ChatAuthor | undefined
    flashing: boolean
    spotlit: boolean
    picking: boolean
    // The quoted message is in the log: a press on the quote goes to it.
    jumps: boolean
    own: boolean
    reported: boolean
    tools: LineTools<M>
}

function MessageLineOf<M extends ChatLogMessage>(
    {message, opens, runsOn, author, quoted, flashing, spotlit, picking, jumps, own, reported, tools}: MessageLineProps<M>,
) {
    const {words, onOpenAuthor} = tools
    const name = opens ? truncate(author.name, AUTHOR_MAX_LENGTH, words.locale) : ""
    const onReply = message.removed ? undefined : tools.onReply
    // Nobody to report once the account is gone.
    const onReport = !own && !author.gone && !message.removed ? tools.onReport : undefined
    const linePicking: LinePicking = {open: picking, set: (open) => tools.pick(message.id, open)}
    const glow = (flashing || spotlit) && <span className="chat-message-glow" aria-hidden="true"/>

    return <li className={messageClass(opens, runsOn, flashing, spotlit)}
               style={author.style}
               data-message={message.id}
               data-at={message.sentAt}>
        {opens && <div className="chat-message-head">
            {tools.lead?.(message)}
            {onOpenAuthor && !author.gone
                ? <button type="button"
                          className="chat-message-author player-name-button"
                          title={author.name}
                          onClick={() => onOpenAuthor(message)}>
                    {tools.renderAuthor?.(message, name) ?? name}
                </button>
                : <span className="chat-message-author">{name}</span>}
            {tools.badges?.(message)}
            <time className="chat-message-time"
                  dateTime={new Date(message.sentAt).toISOString()}>
                {words.clock(message.sentAt)}
            </time>
        </div>}

        {message.replyTo && quoted && <Quote quote={message.replyTo}
                                             author={quoted}
                                             words={words}
                                             jumpTo={jumps ? tools.jumpTo : undefined}/>}

        <div className="chat-message-line">
            {message.removed
                ? <p className="chat-message-text chat-removed">{glow}{words.removed}</p>
                : message.gif
                ? <img className="chat-message-gif"
                       src={message.gif.url}
                       {...fitted(message.gif, GIF_BOX)}
                       alt={words.gif}
                       loading="lazy"
                       decoding="async"/>
                : <p className="chat-message-text">
                    {glow}
                    {tools.renderText?.(message) ?? messageParts(message, !author.links).map((part, index) => part.kind === "link"
                        ? <a key={index} href={part.href} target="_blank" rel="noopener noreferrer nofollow ugc">{part.text}</a>
                        : <Fragment key={index}>{part.text}</Fragment>)}
                </p>}
            {tools.actions?.(message, linePicking)}
            {onReply && <button type="button"
                                className="chat-reply-add"
                                aria-label={words.replyTo(author.name)}
                                title={words.reply}
                                onClick={() => onReply(message)}>
                <ReplyIcon/>
            </button>}
            {onReport && (reported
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

        {tools.under?.(message, linePicking)}
    </li>
}

// A chat shows up to 200 lines, and the page around it draws many times a second.
const MessageLine = memo(MessageLineOf) as typeof MessageLineOf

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

function messageClass(opens: boolean, runsOn: boolean, flashing: boolean, spotlit: boolean): string {
    return [
        "chat-message",
        opens ? "chat-message-opens" : "chat-message-cont",
        runsOn && "chat-message-runs-on",
        flashing && "chat-message-new",
        spotlit && "chat-message-spotlit",
    ].filter(Boolean).join(" ")
}

function atOf(entry: ChatLogEntry<ChatLogMessage, ChatLogAnnouncement>): number {
    return entry.kind === "message" ? entry.message.sentAt : entry.announcement.announcedAt
}

type Entries = readonly ChatLogEntry<ChatLogMessage, ChatLogAnnouncement>[]

// The Unread line goes before this entry.
function unseenBefore(entries: Entries, index: number, unseenAfter: number | null | undefined): boolean {
    const entry = entries[index]
    if (unseenAfter == null || entry === undefined) return false
    return atOf(entry) > unseenAfter && (index === 0 || atOf(entries[index - 1]) <= unseenAfter)
}

function opensRun(entries: Entries, index: number): boolean {
    const entry = entries[index]
    const previous = entries[index - 1]
    return entry.kind !== "message" || startsGroup(previous?.kind === "message" ? previous.message : undefined, entry.message)
}

function continuesRun(entries: Entries, index: number): boolean {
    return entries[index]?.kind === "message" && !opensRun(entries, index)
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
