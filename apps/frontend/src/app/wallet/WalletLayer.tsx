import WalletSale from "./WalletSale.tsx"
import {useId, useLayoutEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {BackIcon, CloseIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import "@clickplanet/ui/Modal.css"
import {t} from "../../i18n/page.ts"
import type {AccountStore} from "../account/accountStore.ts"
import SignInButtons from "../account/SignInButtons.tsx"
import {useAccount} from "../account/useAccount.ts"
import "../account/Account.css"
import {usePanelSound} from "../sound/interfaceSounds.ts"
import RepairOffer from "../streak/RepairOffer.tsx"
import {nameFit} from "../shop/nameFit.ts"
import {ShekelAmount} from "./ShekelAmount.tsx"
import {ShekelIcon} from "./ShekelArt.tsx"
import {WalletHistory, WalletResult} from "./WalletActivity.tsx"
import {WalletPacks, WalletReview} from "./WalletReview.tsx"
import {useWallet, type WalletStore} from "./walletStore.ts"
import "./WalletLayer.css"

type Props = {account: AccountStore}
type Dialog = NonNullable<WalletStore["dialog"]>
const headings = {
    signIn: "collection.signInToBuy",
    wallet: "wallet.title",
    spend: "wallet.purchase",
    topUp: "wallet.topUp",
    result: "wallet.receipt",
    history: "wallet.history",
} as const

export default function WalletLayer({account}: Props) {
    const dialog = useWallet(state => state.dialog)
    return dialog ? <WalletPanel account={account} dialog={dialog}/> : null
}

// A shop, flag form or account panel can still be open. Those dialogs all listen on document,
// so keep Escape and focus traversal in this one layer until the buyer returns to the opener.
function useWalletFocus(view: string) {
    const panel = useRef<HTMLDivElement>(null)
    useLayoutEffect(() => {
        const opener = document.activeElement
        const behind = Array.from(document.querySelectorAll<HTMLElement>(".modal"))
            .filter(modal => !modal.inert && !modal.contains(panel.current))
        for (const modal of behind) modal.inert = true
        const keys = (event: KeyboardEvent) => {
            if (event.key === "Escape") {
                event.stopPropagation()
                event.preventDefault()
                useWallet.getState().close()
            }
            if (event.key !== "Tab" || !panel.current) return
            event.stopPropagation()
            const items = panel.current.querySelectorAll<HTMLElement>("button:enabled, input:enabled, a[href]")
            const first = items[0], last = items[items.length - 1]
            const active = document.activeElement
            if (active === (event.shiftKey ? first : last) || !panel.current.contains(active) || active === panel.current) {
                event.preventDefault()
                const next = event.shiftKey ? last : first
                next?.focus()
            }
        }
        document.addEventListener("keydown", keys, true)
        return () => {
            document.removeEventListener("keydown", keys, true)
            for (const modal of behind) modal.inert = false
            if (opener instanceof HTMLElement) opener.focus({preventScroll: true})
        }
    }, [])
    useLayoutEffect(() => panel.current?.focus({preventScroll: true}), [view])
    return panel
}

function WalletPanel({account, dialog}: Props & {dialog: Dialog}) {
    const [history, setHistory] = useState(false)
    const view = dialog === "wallet" && history ? "history" : dialog
    const panel = useWalletFocus(view)
    const heading = useId()
    const notice = useId()
    const wallet = useWallet()
    const {balance, busy, close, linked, loading, readError} = wallet
    const wide = view === "wallet"
    const balancePending = linked && (loading || balance === undefined)
    // A return page has no mode of its own. Wait for the buyer's verified receipt
    // before describing a payment, including after the store has been disabled.
    const liveMode = view === "result" ? (wallet.topUp ?? wallet.spend)?.liveMode
        : readError ? undefined : wallet.catalog?.liveMode
    const shortage = view === "spend" && !wallet.catalog?.topUpsPaused && wallet.selection && balance !== undefined
        && balance < (wallet.catalog?.prices[wallet.selection.sku] ?? 0)
    const title = t(shortage ? "wallet.open" : headings[view])
    const back = view === "history" ? () => setHistory(false) : view === "topUp" ? wallet.back : undefined
    usePanelSound()

    return createPortal(
        // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
        <div className="modal wallet-backdrop" onClick={event => {
            if (event.target === event.currentTarget) close()
        }}>
            <div className={`modal-content panel wallet-panel${wide ? " wallet-panel--shop" : ""}`}
                 role="dialog" aria-modal="true" tabIndex={-1} ref={panel} aria-labelledby={heading}
                 aria-describedby={liveMode === undefined ? undefined : notice} data-view={view}>
                <div className="wallet-header">
                    {back && <button type="button" className="icon-button wallet-back" aria-label={t("common.back")}
                                     onClick={back} disabled={busy}><BackIcon/></button>}
                    <div className="wallet-heading">
                        <h2 id={heading}>{wide && <ShekelIcon/>}<span className="name-fit" style={nameFit([title])}><span>{title}</span></span></h2>
                        {liveMode !== undefined && <span className="wallet-mode" id={notice}>
                            {t(liveMode ? "wallet.live" : "wallet.test")}
                        </span>}
                    </div>
                    {!readError && (wide ? linked : view === "history" && balance !== undefined && !loading) &&
                        <span className="wallet-total">
                            <span>{t("wallet.balance")}</span>
                            <span className="wallet-total-value">
                                {balancePending ? <span role="status">{t("common.loading")}</span>
                                    : balance !== undefined && <ShekelAmount amount={balance}/>}
                            </span>
                        </span>}
                    <button className="icon-button" type="button" aria-label={t("common.close")} onClick={close}>
                        <CloseIcon/>
                    </button>
                </div>
                <ScrollArea key={view} className="wallet-scroll">
                    <div className="wallet-body">
                        <Content view={view} account={account} onHistory={() => setHistory(true)}/>
                    </div>
                </ScrollArea>
            </div>
        </div>,
        document.body,
    )
}

function Content({account, view, onHistory}: Props & {view: Dialog | "history", onHistory: () => void}) {
    const {balance, linked, readError, mode, catalog, loading, refresh} = useWallet()
    if (view === "signIn") return <SignIn account={account}/>
    if (view === "result") return <WalletResult/>
    const balanceBlocked = readError || (linked && (loading || balance === undefined))
    const readStatus = mode === "error" || readError ? <>
        <p role="alert">{t(mode === "error" ? "wallet.loadError" : "wallet.readError")}</p>
        <button type="button" className="button button-secondary" disabled={loading} onClick={refresh}>
            {t("common.retry")}
        </button>
    </> : <p role="status">{t("common.loading")}</p>
    if (!catalog || mode !== "shekels") return readStatus
    if (view !== "wallet") {
        if (readError || (linked && balance === undefined)) return readStatus
        return view === "history" ? <WalletHistory/> : <WalletReview/>
    }
    return <>
        {readError && readStatus}
        {linked && <RepairOffer/>}
        {!balanceBlocked && !catalog.topUpsPaused && balance !== undefined && balance < 0 && <p role="alert">{t("wallet.debt")}</p>}
        {catalog.sale && !catalog.topUpsPaused && <WalletSale sale={catalog.sale}/>}
        {catalog.topUpsPaused ? <p role="status">{t("wallet.paused")}</p>
            : <WalletPacks catalog={catalog} disabled={balanceBlocked}/>}
        <div className="wallet-foot">
            <p>{t("wallet.rules")}</p>
            {linked && <button type="button" className="wallet-history-button" disabled={balanceBlocked} onClick={onHistory}>
                <Art name="clock" size={22}/>{t("wallet.history")}
            </button>}
        </div>
    </>
}

function SignIn({account}: Props) {
    const user = useAccount(account)
    if (user.kind === "loading") return <p role="status">{t("common.loading")}</p>
    if (user.kind !== "ready" || !user.offered.length) return <p role="alert">{t("shop.world.noSignIn")}</p>
    return <div className="account-panel" aria-busy={user.busy !== undefined}>
        <SignInButtons store={account} state={user}/>
    </div>
}
