import type {CosmeticSlot} from "../../domain/cosmetics.ts"
import type {Key} from "../../i18n/translator.ts"

type Named<Slot extends CosmeticSlot | "pack"> = {id: `${Slot}.${string}`, name: Key & `collection.${string}`}

export type EmoteLines = readonly [victory: string, defeat: string, truce: string, betrayal: string]

export type CosmeticSet = {
    pack: Named<"pack">
    country: string | undefined
    finish: "pl" | "pw" | "void" | "solar" | "aurora" | "tidal"
    frame: Named<"frame"> & {
        side: "feathers" | "reef" | "tendrils" | "sunwing" | "ice" | "wave"
        crest: "eagle" | "lagoon" | "heart" | "sunrise" | "north" | "shell"
    }
    emotes: Named<"emotes"> & {face: "eagle" | "jellyfish" | "void" | "globe", lines: EmoteLines}
    effect: Named<"effect">
}

// Only these exact IDs have set art. Offers and ownership come from the server.
export const cosmeticSets = {
    pl: {
        pack: {id: "pack.pl", name: "collection.poland"},
        country: "pl",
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
        country: "pw",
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
    void: {
        pack: {id: "pack.void", name: "collection.void"},
        country: undefined,
        finish: "void",
        frame: {id: "frame.void", name: "collection.voidFrame", side: "tendrils", crest: "heart"},
        emotes: {
            id: "emotes.void", name: "collection.voidEmotes", face: "void",
            lines: [
                "[The Void celebrates!]",
                "[The Void cries in defeat]",
                "[The Void offers a truce]",
                "[The Void feels betrayed!]",
            ],
        },
        effect: {id: "effect.void", name: "collection.voidEffect"},
    },
} as const satisfies Record<string, CosmeticSet>
