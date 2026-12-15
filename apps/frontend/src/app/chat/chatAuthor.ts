import {ChatAuthor} from "@clickplanet/ui/chat/ChatLog.tsx";
import {Nameplate} from "../../backends/nameplates.ts";
import {nameOf, paintOf} from "../nameplates/nameplate.ts";
import {Unnamed} from "../nameplates/nameplatesStore.ts";
import {authorStyle, quoteStyle} from "./authorStyle.ts";

const authors = new WeakMap<Nameplate, ChatAuthor>()

// Nobody, by the words of the page's language: a test can change it.
let nobody: {deleted: string, gone: ChatAuthor, unread: ChatAuthor} | undefined

// Its name, its color and whether its links are links, as the nameplates say. The same object for the same nameplate:
// a line of the chat draws again only when its author's object changes.
export function authorOf(nameplate: Nameplate | Unnamed | undefined): ChatAuthor {
    if (nameplate) {
        const known = authors.get(nameplate)
        if (known) return known
        const author = authorFrom(nameplate)
        authors.set(nameplate, author)
        return author
    }
    const deleted = nameOf(null)
    if (nobody?.deleted !== deleted) nobody = {deleted, gone: authorFrom(null), unread: authorFrom(undefined)}
    return nameplate === null ? nobody.gone : nobody.unread
}

function authorFrom(nameplate: Nameplate | Unnamed | undefined): ChatAuthor {
    const painted = paintOf(nameplate)
    return {
        name: nameOf(nameplate),
        // Not read yet is a guest until it is: a guest's links are words.
        links: nameplate === null ? true : !(nameplate?.guest ?? true),
        gone: !nameplate,
        style: authorStyle(painted),
        quoteStyle: quoteStyle(painted),
    }
}
