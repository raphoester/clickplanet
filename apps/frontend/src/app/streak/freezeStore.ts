import {useEffect, useReducer, useState} from "react"
import {create} from "zustand"
import type {Offer} from "../../backends/coins.ts"
import type {Progress, ProgressReader} from "../../backends/progression.ts"
import {buy, COINS_READ_AGAIN_MS, type CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import {useWallet, type WalletStore} from "../wallet/walletStore.ts"

export type FreezeStock = Pick<Progress, "freezesHeld" | "freezeLimit" | "freezeSlots">
type Source = {accountId: string, progress: ProgressReader}

type FreezeStore = {
    source?: Source
    settling: boolean
    revision: number
}

const useFreezes = create<FreezeStore>()(() => ({settling: false, revision: 0}))

// The streak moment already knows the signed-in player and their progression reader. The shop needs
// only that reader, and only while its freeze shelf is open. The profile uses its own stats read.
export function useFreezeSource(accountId?: string, progress?: ProgressReader) {
    useEffect(() => {
        if (!accountId || !progress) return
        useFreezes.setState({source: {accountId, progress}})
        return () => useFreezes.setState(useFreezes.getInitialState(), true)
    }, [accountId, progress])
}

export function sellsFreeze(wallet: WalletStore) {
    return wallet.mode === "shekels" && !!wallet.catalog?.prices.freeze
}

// The displayed stock can already account for missed days before the next take consumes the
// freezes. Progression knows the capacity it will accept right now. Unknown capacity blocks buying.
export function fits(stock: FreezeStock | undefined, quantity: number): boolean | undefined {
    if (stock?.freezeSlots !== undefined) return quantity <= stock.freezeSlots
    if (stock?.freezeLimit !== undefined) return stock.freezesHeld + quantity <= stock.freezeLimit
}

function walletBusy(state: WalletStore) {
    return state.pendingFreeze || state.dialog !== undefined || state.busy
}

// Two presses can arrive before React has committed the disabled buttons.
export function freezeBusyNow() {
    return useCoins.getState().buying !== undefined || useFreezes.getState().settling || walletBusy(useWallet.getState())
}

export function useFreezeControls() {
    const buying = useCoins(state => state.buying !== undefined)
    const settling = useFreezes(state => state.settling)
    const pending = useWallet(state => state.pendingFreeze)
    const checking = useWallet(state => state.busy)
    const blocked = useWallet(walletBusy)
    return {busy: buying || settling || blocked, settling, pending, checking}
}

// A coin debit precedes the asynchronous grant or refund. Keep both currencies locked until the
// normal coin reconciliation, even when switching panels. Never add to the stock optimistically.
export async function buyFreeze(source: Source, backend: CoinsBackend, offer: Offer) {
    if (useFreezes.getState().source !== source || freezeBusyNow()) return
    useFreezes.setState({settling: true})
    const accepted = await buy(backend, offer)
    if (useFreezes.getState().source !== source) return
    if (!accepted) {
        useFreezes.setState({settling: false})
        return
    }
    setTimeout(() => {
        if (useFreezes.getState().source === source) {
            useFreezes.setState(state => ({settling: false, revision: state.revision + 1}))
        }
    }, COINS_READ_AGAIN_MS)
}

// Remount a stock read on verified delivery (including a receipt checked later), after a refund
// at the cap, and on returning to a tab that may have an old count.
export function useFreezeRevision() {
    const enabled = useWallet(sellsFreeze)
    const delivered = useWallet(state => state.deliveredFreeze)
    const repaired = useWallet(state => state.deliveredRepair)
    const coins = useFreezes(state => state.revision)
    const [updates, refresh] = useReducer((n: number) => n + 1, 0)
    useEffect(() => {
        if (!enabled) return
        const visible = () => {
            if (!document.hidden) refresh()
        }
        document.addEventListener("visibilitychange", visible)
        const stop = useWallet.subscribe(({spend}, previous) => {
            if (spend?.sku === "freeze" && spend.state === "refunded" && spend !== previous.spend) refresh()
        })
        return () => {
            stop()
            document.removeEventListener("visibilitychange", visible)
        }
    }, [enabled])
    return enabled ? `:${delivered}:${repaired}:${coins}:${updates}` : ""
}

export function useShopFreezes() {
    const linked = useWallet(state => sellsFreeze(state) && state.linked)
    const source = useFreezes(state => linked ? state.source : undefined)
    const revision = useFreezeRevision()
    const [attempt, retry] = useState(0)
    const [read, setRead] = useState<{source: Source, revision: string, attempt: number, stock?: FreezeStock}>()

    useEffect(() => {
        if (!source) return
        let stale = false
        void source.progress.progress(source.accountId, true).then(stock => {
            if (!stale) setRead({source, revision, attempt, stock})
        }, () => {
            if (!stale) setRead({source, revision, attempt})
        })
        return () => {
            stale = true
        }
    }, [source, revision, attempt])

    const current = read && read.source === source && read.revision === revision && read.attempt === attempt
    return {
        source,
        stock: current ? read.stock : undefined,
        retry: current && fits(read.stock, 1) === undefined ? () => retry(n => n + 1) : undefined,
    }
}
