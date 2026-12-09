// What a line that shows one thing at a time was told, the newest last. The newest shows; once it is done, the one
// before it shows again.

// The list with `item` told: it takes the place of what it replaces, at the end.
export function tell<T>(told: readonly T[], item: T, replaces: (was: T) => boolean): T[] {
    return [...told.filter((was) => !replaces(was)), item]
}

export function newest<T>(told: readonly T[]): T | undefined {
    return told.at(-1)
}

export function without<T>(told: readonly T[], done: T): T[] {
    return told.filter((was) => was !== done)
}
