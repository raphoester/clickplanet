import type {CosmeticSlot} from "../../domain/cosmetics.ts"
import type {Key} from "../../i18n/translator.ts"

type Named<Slot extends CosmeticSlot | "pack"> = {id: `${Slot}.${string}`, name: Key & `collection.${string}`}

export type EmoteLines = readonly [victory: string, defeat: string, truce: string, betrayal: string]

type CountrySet = {
    pack: Named<"pack">
    finish: "pl" | "solar" | "aurora" | "tidal"
    frame: Named<"frame"> & {
        side: "feathers" | "sunwing" | "ice" | "wave"
        crest: "eagle" | "sunrise" | "north" | "shell"
    }
    emotes: Named<"emotes"> & {face: "eagle" | "globe", lines: EmoteLines}
}

// Only these exact IDs have country art. Offers and ownership come from the server.
export const countrySets = {
    pl: {
        pack: {id: "pack.pl", name: "collection.poland"},
        finish: "pl",
        frame: {id: "frame.pl", name: "collection.polandFrame", side: "feathers", crest: "eagle"},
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
