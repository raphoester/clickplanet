// A room's chat as the page holds it: ClickPlanet's log (apps/frontend/src/domain/chatLog.ts), trimmed to one room's
// text messages.
export const MAX_TEXT_LENGTH = 280

// Messages of one sender this close together share its name line.
export const GROUP_WINDOW_MS = 4 * 60_000

export type ChatMessage = {
    id: string
    sentAt: number
    // The sender's guest id: what a kick names.
    guest: string
    name: string
    text: string
    mine: boolean
}

export function countRunes(value: string): number {
    return [...value].length
}

// The log with the messages it had not got yet, oldest first: a message it holds already is not added twice, so a
// history read after a reconnect does no harm.
export function withMessages(log: readonly ChatMessage[], incoming: readonly ChatMessage[]): ChatMessage[] {
    const held = new Set(log.map((message) => message.id))
    const added = incoming.filter((message) => !held.has(message.id))
    if (added.length === 0) return log as ChatMessage[]
    return [...log, ...added].sort((a, b) => a.sentAt - b.sentAt)
}

// Whether the message opens a new group, with its sender's name over it.
export function startsGroup(previous: ChatMessage | undefined, message: ChatMessage, window: number = GROUP_WINDOW_MS): boolean {
    if (previous === undefined) return true
    if (previous.guest !== message.guest) return true
    return message.sentAt - previous.sentAt > window
}
