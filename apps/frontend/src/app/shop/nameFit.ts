import type {CSSProperties} from "react"
import "./nameFit.css"

// The style of a group whose names wear `name-fit`: the length of the group's longest word, in characters. Every name
// of the group gets one size, the one at which that word fits its box.
export function nameFit(names: readonly string[]): CSSProperties {
    const longest = Math.max(1, ...names.flatMap((name) => name.split(/\s+/)).map((word) => [...word].length))
    return {"--name-chars": longest} as CSSProperties
}
