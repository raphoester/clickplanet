import type {ChatMessage} from "../../backends/chat.ts"
import type {Nameplate} from "../../backends/nameplates.ts"
import {cosmeticSets, type EmoteLines} from "../cosmetics/cosmeticSets.ts"

// These lines are the entire message on the wire and in moderation, quotes and older clients.
// Keep them stable across languages and independent of the collection's display names.
const labels = ["chat.emote.victory", "chat.emote.defeat", "chat.emote.truce", "chat.emote.betrayal"] as const

function pack(id: string, lines: EmoteLines) {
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

export const emotePacks = [rivals, ...Object.values(cosmeticSets).map(({emotes}) => pack(emotes.id, emotes.lines))]

export type Pack = ReturnType<typeof pack>
export type Emote = Pack["emotes"][number]

export const emoteByText = new Map(emotePacks.flatMap(pack => pack.emotes).map(emote => [emote.text, emote]))

export function emoteOf(message: ChatMessage, author: Nameplate | null | undefined): Emote | undefined {
    if (author?.guest !== false) return
    return emoteIn(message)
}

// The emote a message's words name, whoever sent it: only an account's is drawn (emoteOf).
export function emoteIn(message: ChatMessage): Emote | undefined {
    if (message.removed || message.gif || !message.authorAccountId) return
    return emoteByText.get(message.text)
}
