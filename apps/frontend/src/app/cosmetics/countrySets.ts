import type {CosmeticSlot} from "../../domain/cosmetics.ts"
import type {Key} from "../../i18n/translator.ts"

type Named<Slot extends CosmeticSlot | "pack"> = {id: `${Slot}.${string}`, name: Key & `collection.${string}`}

export type EmoteLines = readonly [victory: string, defeat: string, truce: string, betrayal: string]

type CountrySet = {
    pack: Named<"pack">
    finish: "pl" | "solar" | "aurora" | "tidal"
    nameplate: Named<"nameplate"> & {crest: "eagle" | "sunrise" | "north" | "shell"}
    frame: Named<"frame"> & {end: "feather" | "orbit"}
    emotes: Named<"emotes"> & {face: "eagle" | "globe", lines: EmoteLines}
}

// Only these exact IDs have country art. Offers and ownership come from the server.
export const countrySets = {
    pl: {
        pack: {id: "pack.pl", name: "collection.poland"},
        finish: "pl",
        nameplate: {id: "nameplate.pl", name: "collection.polandNameplate", crest: "eagle"},
        frame: {id: "frame.pl", name: "collection.polandFrame", end: "feather"},
        emotes: {
            id: "emotes.pl", name: "collection.polandEmotes", face: "eagle",
            // Stable moderated chat text, in reaction order.
            lines: [
                "[Polish eagle celebrates!]",
                "[Polish eagle cries in defeat]",
                "[Polish eagle offers a truce]",
                "[Polish eagle feels betrayed!]",
            ],
        },
    },
} as const satisfies Record<string, CountrySet>

const sets = Object.values(countrySets)

export function countrySetFor(slot: "nameplate" | "frame" | "emotes", id: string) {
    return sets.find(set => set[slot].id === id)
}
