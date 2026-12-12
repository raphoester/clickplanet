import type {ChatMessage} from "../../backends/chat.ts"
import type {Nameplate} from "../../backends/nameplates.ts"

// These lines are the entire message on the wire and in moderation, quotes and older clients.
// Keep them stable across languages and independent of the collection's display names.
const labels = ["chat.emote.victory", "chat.emote.defeat", "chat.emote.truce", "chat.emote.betrayal"] as const

function pack(id: string, lines: [string, string, string, string]) {
    const emotes = ([0, 1, 2, 3] as const).map(reaction => ({
        design: id, reaction, label: labels[reaction], text: lines[reaction],
    }))
    return {id, emotes}
}

export const rivals = pack("emotes.rivals", [
    "[Globe celebrates!]",
    "[Globe cries in defeat]",
    "[Globe offers a truce]",
    "[Globe feels betrayed!]",
])

export const poland = pack("emotes.pl", [
    "[Polish eagle celebrates!]",
    "[Polish eagle cries in defeat]",
    "[Polish eagle offers a truce]",
    "[Polish eagle feels betrayed!]",
])

export type Pack = ReturnType<typeof pack>
export type Emote = Pack["emotes"][number]

const emoteByText = new Map([...rivals.emotes, ...poland.emotes].map(emote => [emote.text, emote]))

export function emoteOf(message: ChatMessage, author: Nameplate | null | undefined): Emote | undefined {
    if (message.removed || message.gif || !message.authorAccountId || author?.guest !== false) return
    return emoteByText.get(message.text)
}
