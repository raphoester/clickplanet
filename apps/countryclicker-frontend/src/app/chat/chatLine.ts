import type {ChatLogMessage} from "@clickplanet/ui/chat/chatLog.ts"
import type {ChatMessage} from "../../domain/chatLog.ts"

// A room's message as the shared log reads it: its author is the sender's guest id.
export type ChatLine = ChatMessage & ChatLogMessage

export function lineOf(message: ChatMessage): ChatLine {
    return {...message, authorAccountId: message.guest}
}
