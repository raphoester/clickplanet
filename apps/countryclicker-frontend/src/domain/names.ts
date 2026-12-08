// ClickPlanet's username rules, copied (apps/frontend, backends/player.ts): the page refuses at once what the server
// would. The server also refuses the banned names, which the page does not list.
export const MIN_NAME_LENGTH = 3
export const MAX_NAME_LENGTH = 15
// maxLength counts UTF-16 units; the rule counts code points.
export const MAX_INPUT_LENGTH = MAX_NAME_LENGTH * 2

const GUEST_PREFIX = "guest_"
const NAME_CHARACTERS = /^[\p{L}\p{Mn}\p{Mc}\p{Nd}_ ]+$/u
const INVISIBLE = /[\p{Default_Ignorable_Code_Point}\p{Variation_Selector}]/u
const STRAY_MARKS = /(^|[^\p{L}\p{M}])\p{M}|\p{M}{4}/u
const LOOKALIKE_SCRIPTS = [/\p{Script=Latin}/u, /\p{Script=Greek}/u, /\p{Script=Cyrillic}/u]

export function nameOf(typed: string): string {
    return typed.normalize("NFC").replace(/^ +| +$/g, "")
}

export function isValidName(name: string): boolean {
    const length = [...name].length
    return length >= MIN_NAME_LENGTH
        && length <= MAX_NAME_LENGTH
        && NAME_CHARACTERS.test(name)
        && !INVISIBLE.test(name)
        && !STRAY_MARKS.test(name)
        && !name.includes("  ")
        && name === nameOf(name)
        && LOOKALIKE_SCRIPTS.filter((script) => script.test(name)).length <= 1
        && !folded(name).startsWith(GUEST_PREFIX)
}

function folded(name: string): string {
    return name.normalize("NFKC").toLowerCase()
}
