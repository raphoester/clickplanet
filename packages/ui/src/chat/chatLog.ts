// A chat's log as a page holds it: what the shared log and composer read of a message, and the log's arithmetic.
// Each game's own message is one of these with more on it.

export type Gif = {
    url: string
    width: number
    height: number
}

export type ChatQuote = {
    messageId: string
    authorAccountId: string
    text: string
    removed?: boolean
    gif?: Gif
}

export type ChatLogMessage = {
    id: string
    sentAt: number
    // Who said it: a run of lines is one author's. Empty for nobody.
    authorAccountId: string
    text: string
    replyTo?: ChatQuote
    removed?: boolean
    // A message shows a text or a GIF, never both.
    gif?: Gif
}

// A line nobody sent.
export type ChatLogAnnouncement = {
    id: string
    announcedAt: number
}

export function countRunes(value: string): number {
    return [...value].length
}

export const CHAT_LOG_LIMIT = 200

export type ChatLogEntry<M, A> =
    | {kind: "message", message: M}
    | {kind: "announcement", announcement: A}

export function interleave<M extends ChatLogMessage, A extends ChatLogAnnouncement>(
    messages: readonly M[],
    announcements: readonly A[],
    limit: number = CHAT_LOG_LIMIT,
): ChatLogEntry<M, A>[] {
    const entries: ChatLogEntry<M, A>[] = []

    let a = 0
    if (messages.length > 0 && messages.length >= limit) {
        while (a < announcements.length && announcements[a].announcedAt < messages[0].sentAt) a++
    }
    for (const message of messages) {
        while (a < announcements.length && announcements[a].announcedAt < message.sentAt) {
            entries.push({kind: "announcement", announcement: announcements[a++]})
        }
        entries.push({kind: "message", message})
    }
    while (a < announcements.length) entries.push({kind: "announcement", announcement: announcements[a++]})

    return entries
}

export function addMessages<M extends ChatLogMessage>(
    log: readonly M[],
    incoming: readonly M[],
    limit: number = CHAT_LOG_LIMIT,
): M[] {
    const known = new Set(log.map(message => message.id))
    const added = incoming.filter(message => {
        if (known.has(message.id)) return false
        known.add(message.id)
        return true
    })

    if (added.length === 0) return log as M[]

    const merged = [...log, ...added].sort(byArrival)
    return merged.length > limit ? merged.slice(merged.length - limit) : merged
}

// The log with a message an operator removed kept in its place, emptied, and the quote of every reply to it emptied
// too. `emptied` is what else the game's message loses: its reactions.
export function withRemoved<M extends ChatLogMessage>(log: readonly M[], id: string, emptied?: Partial<M>): M[] {
    const removes = (message: M) => message.id === id && !message.removed
    const empties = (message: M) => message.replyTo?.messageId === id && !message.replyTo.removed
    if (!log.some(message => removes(message) || empties(message))) return log as M[]

    return log.map(message => {
        if (removes(message)) return {...message, text: "", gif: undefined, ...emptied, removed: true}
        if (empties(message)) return {...message, replyTo: {...message.replyTo!, text: "", gif: undefined, removed: true}}
        return message
    })
}

export function unreadSince(log: readonly ChatLogMessage[], lastSeenId: string | undefined): number {
    if (lastSeenId === undefined) return log.length

    const index = log.findIndex(message => message.id === lastSeenId)
    return index === -1 ? log.length : log.length - 1 - index
}

export function idsSince(log: readonly ChatLogMessage[], lastSeenId: string | undefined): string[] {
    const count = unreadSince(log, lastSeenId)
    return count === 0 ? [] : log.slice(log.length - count).map(message => message.id)
}

export function newestAt(
    messages: readonly ChatLogMessage[],
    announcements: readonly ChatLogAnnouncement[],
): number | undefined {
    const times = [messages[messages.length - 1]?.sentAt, announcements[announcements.length - 1]?.announcedAt]
        .filter((at): at is number => at !== undefined)
    return times.length === 0 ? undefined : Math.max(...times)
}

export function unseenAfter<M extends ChatLogMessage>(
    messages: readonly M[],
    announcements: readonly ChatLogAnnouncement[],
    seenUntil: number,
    own: (message: M) => boolean,
): number {
    return messages.filter(message => message.sentAt > seenUntil && !own(message)).length
        + announcements.filter(announcement => announcement.announcedAt > seenUntil).length
}

export function quoteOf(message: ChatLogMessage): ChatQuote {
    return {
        messageId: message.id,
        authorAccountId: message.authorAccountId,
        text: message.text,
        gif: message.gif,
    }
}

export const GROUP_WINDOW_MS = 4 * 60_000

export function startsGroup(
    previous: ChatLogMessage | undefined,
    message: ChatLogMessage,
    window: number = GROUP_WINDOW_MS,
): boolean {
    if (previous === undefined) return true
    if (message.replyTo !== undefined) return true
    if (previous.authorAccountId !== message.authorAccountId) return true
    return message.sentAt - previous.sentAt > window
}

export function compareIds(a: string, b: string): number {
    return a < b ? -1 : a > b ? 1 : 0
}

// No bigger than it is nor than the box, in its own shape: the line holds its place before the image comes.
export function fitted(gif: Gif, box: {width: number, height: number}): {width: number, height: number} {
    const scale = Math.min(1, box.width / gif.width, box.height / gif.height)
    return {width: Math.round(gif.width * scale), height: Math.round(gif.height * scale)}
}

function byArrival(a: ChatLogMessage, b: ChatLogMessage): number {
    if (a.sentAt !== b.sentAt) return a.sentAt - b.sentAt
    return compareIds(a.id, b.id)
}
