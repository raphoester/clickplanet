import {useEffect} from "react"
import {create} from "zustand"
import {Cosmetics, MAX_WORN_ASKED} from "../../backends/cosmetics.ts"
import {currentWorn, WornCosmetics} from "../../domain/cosmetics.ts"

export const WORN_BATCH_MS = 16
export const WORN_FRESH_MS = 5 * 60_000
export const WORN_RETRY_MS = 60_000
export const EMOTE_RECHECK_MS = 30_000
const NONE: WornCosmetics = {}

type Reader = Pick<Cosmetics, "getWornCosmetics">
type WornStore = {
    byAccount: ReadonlyMap<string, WornCosmetics>
    serve: (reader?: Reader) => void
    ask: (accountId: string) => void
    hintEmote: (accountId: string, pack: string) => void
    learn: (accountId: string, worn: WornCosmetics) => void
    expire: (accountId: string) => void
}

export const useWorn = create<WornStore>()((set, get) => {
    let backend: Reader | undefined
    let timer: ReturnType<typeof setTimeout> | undefined
    let wakeAt = Infinity
    const asked = new Set<string>()
    const due = new Map<string, number>()
    const emoteDue = new Map<string, number>()
    const rechecks = new Map<string, number>()
    // An own change or new backend removes this batch's claim to answer for the account.
    const reading = new Map<string, {batch: readonly string[], hint?: string}>()

    function keep(found: ReadonlyMap<string, WornCosmetics>) {
        const current = get().byAccount
        let changed: Map<string, WornCosmetics> | undefined
        for (const [id, appearance] of found) {
            const worn = currentWorn(appearance)
            const before = current.get(id)
            if (before && before.frame === worn.frame && before.emotes === worn.emotes
                && before.badge === worn.badge && before.effect === worn.effect) continue
            changed ??= new Map(current)
            changed.set(id, worn)
        }
        if (changed) set({byAccount: changed})
    }

    async function read(from: Reader, ids: string[]) {
        for (const id of ids) reading.set(id, {batch: ids})
        let found: ReadonlyMap<string, WornCosmetics> | undefined
        try {
            found = await from.getWornCosmetics(ids)
        } catch {
            // Keep the last appearance until another read succeeds.
        }
        const next = new Map<string, WornCosmetics>()
        const now = Date.now()
        const until = now + (found ? WORN_FRESH_MS : WORN_RETRY_MS)
        for (const id of ids) {
            const pending = reading.get(id)
            if (pending?.batch !== ids) continue
            reading.delete(id)
            due.set(id, until)
            if (!found) {
                emoteDue.set(id, until)
                continue
            }
            const worn = found.get(id) ?? NONE
            next.set(id, worn)
            if (pending.hint && pending.hint !== worn.emotes) {
                const at = Math.max(now + WORN_BATCH_MS, emoteDue.get(id) ?? 0)
                rechecks.set(id, at)
                schedule(at)
            }
        }
        keep(next)
    }

    // Share one timer. A normal batch can run before a cooling author's follow-up.
    function schedule(at = Date.now() + WORN_BATCH_MS) {
        if (!backend || at >= wakeAt) return
        clearTimeout(timer)
        wakeAt = at
        timer = setTimeout(() => {
            timer = undefined
            wakeAt = Infinity
            if (!backend) return
            const now = Date.now()
            let next = Infinity
            for (const [id, ready] of rechecks) {
                if (ready > now) {
                    next = Math.min(next, ready)
                    continue
                }
                rechecks.delete(id)
                emoteDue.set(id, now + EMOTE_RECHECK_MS)
                asked.add(id)
            }
            schedule(next)
            const ids = [...asked]
            asked.clear()
            for (let i = 0; i < ids.length; i += MAX_WORN_ASKED) void read(backend, ids.slice(i, i + MAX_WORN_ASKED))
        }, Math.max(0, at - Date.now()))
    }

    return {
        byAccount: new Map(),
        serve: (reader) => {
            if (reader && reader === backend) return
            backend = reader
            clearTimeout(timer)
            timer = undefined
            wakeAt = Infinity
            due.clear()
            emoteDue.clear()
            rechecks.clear()
            reading.clear()
            if (!reader) asked.clear()
            set({byAccount: new Map()})
            if (asked.size) schedule()
        },
        ask: (id) => {
            if (!id || reading.has(id) || (due.get(id) ?? 0) > Date.now()) return
            asked.add(id)
            schedule()
        },
        hintEmote: (id, pack) => {
            // Only the latest live line can challenge an outstanding read, even on a cold cache.
            const pending = reading.get(id)
            if (pending) {
                pending.hint = pack
                return
            }
            // Anyone can type the line. Let the next reader check early, at most once per author across packs.
            const cached = get().byAccount.get(id)
            if (!cached || cached.emotes === pack || rechecks.has(id)) return
            const now = Date.now()
            if ((due.get(id) ?? 0) <= now || (emoteDue.get(id) ?? 0) > now) return
            emoteDue.set(id, now + EMOTE_RECHECK_MS)
            due.delete(id)
        },
        learn: (id, worn) => {
            if (!id) return
            asked.delete(id)
            rechecks.delete(id)
            reading.delete(id)
            due.set(id, Date.now() + WORN_FRESH_MS)
            keep(new Map([[id, worn]]))
        },
        expire: (id) => {
            rechecks.delete(id)
            reading.delete(id)
            due.delete(id)
            get().ask(id)
        },
    }
})

// As for badges, only a render after freshness ends asks again. No timer per name.
export function useWornCosmetics(accountId?: string): WornCosmetics {
    const worn = useWorn(({byAccount}) => accountId ? byAccount.get(accountId) : undefined)
    useEffect(() => {
        if (accountId) useWorn.getState().ask(accountId)
    })
    return worn ?? NONE
}
