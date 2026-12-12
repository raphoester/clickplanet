import type {CosmeticSlot} from "../../domain/cosmetics.ts"
import type {Key} from "../../i18n/translator.ts"

type Named<Slot extends CosmeticSlot | "pack"> = {id: `${Slot}.${string}`, name: Key & `collection.${string}`}

export type EmoteLines = readonly [victory: string, defeat: string, truce: string, betrayal: string]

type CountrySet = {
    pack: Named<"pack">
    finish: "pl" | "pw" | "solar" | "aurora" | "tidal"
    frame: Named<"frame"> & {
        side: "feathers" | "reef" | "sunwing" | "ice" | "wave"
        crest: "eagle" | "lagoon" | "sunrise" | "north" | "shell"
    }
    emotes: Named<"emotes"> & {face: "eagle" | "jellyfish" | "globe", lines: EmoteLines}
    effect: Named<"effect">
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
        effect: {id: "effect.pl", name: "collection.polandEffect"},
    },
    pw: {
        pack: {id: "pack.pw", name: "collection.palau"},
        finish: "pw",
        frame: {id: "frame.pw", name: "collection.palauFrame", side: "reef", crest: "lagoon"},
        emotes: {
            id: "emotes.pw", name: "collection.palauEmotes", face: "jellyfish",
            lines: [
                "[Palau jellyfish celebrates!]",
                "[Palau jellyfish cries in defeat]",
                "[Palau jellyfish offers a truce]",
                "[Palau jellyfish feels betrayed!]",
            ],
        },
        effect: {id: "effect.pw", name: "collection.palauEffect"},
    },
} as const satisfies Record<string, CountrySet>
