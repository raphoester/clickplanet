import type {ChatAnnouncement, ChatMessage} from "../backends/chat.ts";
import {ChatLogEntry as LogEntry, withRemoved as removedFrom} from "@clickplanet/ui/chat/chatLog.ts";

// The log's arithmetic is the shared chat's: both games count, order and group their lines the same way.
export {addAnnouncements, addMessages, CHAT_LOG_LIMIT, GROUP_WINDOW_MS, idsSince, interleave, newestAt, quoteOf, startsGroup, unreadSince,
    unseenAfter} from "@clickplanet/ui/chat/chatLog.ts";

export type ChatLogEntry = LogEntry<ChatMessage, ChatAnnouncement>

export function withRemoved(log: readonly ChatMessage[], id: string): ChatMessage[] {
    return removedFrom(log, id, {reactions: []})
}

export function accountSentUnder(log: readonly ChatMessage[], sent: ReadonlySet<string>): string | undefined {
    for (let i = log.length - 1; i >= 0; i--) {
        if (sent.has(log[i].id) && log[i].authorAccountId !== "") return log[i].authorAccountId
    }
    return undefined
}

