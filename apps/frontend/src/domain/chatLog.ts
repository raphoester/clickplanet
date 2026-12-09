import type {ChatAnnouncement, ChatMessage} from "../backends/chat.ts";
import {CHAT_LOG_LIMIT, ChatLogEntry as LogEntry, compareIds, withRemoved as removedFrom} from "@clickplanet/ui/chat/chatLog.ts";

// The log's arithmetic is the shared chat's: both games count, order and group their lines the same way.
export {addMessages, CHAT_LOG_LIMIT, GROUP_WINDOW_MS, idsSince, interleave, newestAt, quoteOf, startsGroup, unreadSince,
    unseenAfter} from "@clickplanet/ui/chat/chatLog.ts";

export type ChatLogEntry = LogEntry<ChatMessage, ChatAnnouncement>

export function addAnnouncements(
    log: readonly ChatAnnouncement[],
    incoming: readonly ChatAnnouncement[],
    limit: number = CHAT_LOG_LIMIT,
): ChatAnnouncement[] {
    const known = new Set(log.map(announcement => announcement.id))
    const added = incoming.filter(announcement => {
        if (known.has(announcement.id)) return false
        known.add(announcement.id)
        return true
    })

    if (added.length === 0) return log as ChatAnnouncement[]

    const merged = [...log, ...added].sort((a, b) => a.announcedAt - b.announcedAt || compareIds(a.id, b.id))
    return merged.length > limit ? merged.slice(merged.length - limit) : merged
}

export function withRemoved(log: readonly ChatMessage[], id: string): ChatMessage[] {
    return removedFrom(log, id, {reactions: []})
}

export function accountSentUnder(log: readonly ChatMessage[], sent: ReadonlySet<string>): string | undefined {
    for (let i = log.length - 1; i >= 0; i--) {
        if (sent.has(log[i].id) && log[i].authorAccountId !== "") return log[i].authorAccountId
    }
    return undefined
}

