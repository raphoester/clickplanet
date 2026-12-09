// A room's chat as the page holds it. The log's arithmetic (order, groups, unread) is the shared chat's
// (packages/ui/src/chat/chatLog.ts), ClickPlanet's.
export const MAX_TEXT_LENGTH = 280

export type ChatMessage = {
    id: string
    sentAt: number
    // The sender's guest id: what a kick names.
    guest: string
    name: string
    text: string
    mine: boolean
}
