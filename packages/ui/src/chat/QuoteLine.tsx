import {ReactNode} from "react";
import {ReplyIcon} from "../icons.tsx";
import {truncate} from "../truncate.ts";
import {ChatQuote} from "./chatLog.ts";

export const QUOTE_MAX_LENGTH = 100

const QUOTE_AUTHOR_MAX_LENGTH = 16

export type QuoteLead = "inReplyTo" | "replyingTo"

// The parts of a quote's sentence: the page's language puts them in its order.
export type QuoteParts = {
    hidden: (children: ReactNode) => ReactNode
    author: ReactNode
    text: ReactNode
}

export type QuoteWords = {
    removed: string
    gif: string
    quote: (lead: QuoteLead, parts: QuoteParts) => ReactNode
    // The language the names and texts are cut in.
    locale?: string
}

export default function QuoteLine({quote, lead, author, words}: {quote: ChatQuote, lead: QuoteLead, author: string, words: QuoteWords}) {
    return <>
        <ReplyIcon size={12}/>
        {words.quote(lead, {
            hidden: (children) => <span className="sr-only">{children}</span>,
            author: <span className="chat-quote-author">{truncate(author, QUOTE_AUTHOR_MAX_LENGTH, words.locale)}</span>,
            text: quote.removed
                ? <span className="chat-quote-text chat-removed">{words.removed}</span>
                : <span className="chat-quote-text">{truncate(quote.gif ? words.gif : quote.text, QUOTE_MAX_LENGTH, words.locale)}</span>,
        })}
    </>
}
