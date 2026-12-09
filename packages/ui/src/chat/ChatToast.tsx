import {truncate} from "../truncate.ts";
import {ChatAuthor} from "./ChatLog.tsx";
import "./chat.css"

const PEEK_AUTHOR_MAX_LENGTH = 12

const PEEK_TEXT_MAX_LENGTH = 80

export type ChatToastProps = {
    author: ChatAuthor
    // What the line says, in words: a GIF is its word.
    text: string
    // The button's name: it is the one thing on screen that opens the chat.
    label: string
    locale?: string
    onOpen: () => void
}

// The newest line, as a balloon over the page while the chat is closed on a phone. The game places it.
export default function ChatToast({author, text, label, locale, onOpen}: ChatToastProps) {
    return <button type="button"
                   className="chat-toast"
                   style={author.style}
                   aria-label={label}
                   onClick={onOpen}>
        <span className="chat-toast-author" aria-hidden="true">{truncate(author.name, PEEK_AUTHOR_MAX_LENGTH, locale)}</span>
        <span className="chat-toast-text" aria-hidden="true">{truncate(text, PEEK_TEXT_MAX_LENGTH, locale)}</span>
    </button>
}
