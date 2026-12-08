// The name the guest picked, kept in localStorage: a new guest of the same browser gets it again.
export const NAME_STORAGE_KEY = "countryclicker-name"

export type NameStore = {
    read(): string | undefined
    write(name: string): void
}

export function localNameStore(): NameStore {
    return {
        read() {
            try {
                return window.localStorage.getItem(NAME_STORAGE_KEY) ?? undefined
            } catch {
                return undefined
            }
        },
        write(name) {
            try {
                window.localStorage.setItem(NAME_STORAGE_KEY, name)
            } catch {
                // storage unavailable: the name lasts as long as the guest
            }
        },
    }
}
