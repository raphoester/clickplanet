import {KeyboardEvent, ReactNode, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import BonusIcon from "@clickplanet/ui/BonusIcon.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {useFitSteps, type FitOptions} from "@clickplanet/ui/useFitSteps.ts"
import {t} from "../../i18n/page.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {usePanelSound} from "../sound/interfaceSounds.ts"
import {ShekelAmount} from "../wallet/ShekelAmount.tsx"
import {ShekelIcon} from "../wallet/ShekelArt.tsx"
import {useWallet} from "../wallet/walletStore.ts"
import FlagWorld from "./FlagWorld.tsx"
import OfferShelf from "./OfferShelf.tsx"
import {ShopTab, useShopPanel} from "./shopPanelStore.ts"
import {useShop} from "./shopStore.ts"
import {useShopDisplay} from "./useShopDisplay.ts"
import "../level/Level.css"
import "./ShopPanel.css"

// The steps the title takes until it fits beside the pills: whole, then without its logo, then smaller. The pills
// never give way.
const TITLE_STEPS = ["", "bare", "small"] as const
const TITLE_FIT: FitOptions = {mark: "data", fits: (title) => title.scrollWidth <= title.clientWidth + 1}
// The tabs share the head's row while they fit it on one line; else they take a row of their own, never two and one.
const HEAD_STEPS = ["", "shop-panel-head--stacked"] as const
const HEAD_FIT: FitOptions = {fits: (head) => {
    const tabs = head.querySelector<HTMLElement>(".shop-panel-tabs")
    if (!tabs) return true
    if (tabs.scrollWidth > tabs.clientWidth + 1) return false
    const title = head.querySelector("h2")?.getBoundingClientRect()
    const row = tabs.getBoundingClientRect()
    return !title || title.right <= row.left + 1 || row.right <= title.left + 1
}}

export type ShopCollection = {label: string, content: ReactNode}

type ShopPanelProps = {
    backend: CoinsBackend
    onClose: () => void
    collection?: ShopCollection
}

function navigateTabs(event: KeyboardEvent<HTMLDivElement>) {
    const row = event.currentTarget
    const buttons = Array.from(row.querySelectorAll<HTMLButtonElement>('[role="tab"]'))
    const index = buttons.findIndex((button) => button === event.target)
    if (index < 0) return
    const step = getComputedStyle(row).direction === "rtl" ? -1 : 1
    let next: number
    switch (event.key) {
        case "ArrowRight": next = index + step; break
        case "ArrowLeft": next = index - step; break
        case "Home": next = 0; break
        case "End": next = buttons.length - 1; break
        default: return
    }
    event.preventDefault()
    const button = buttons[(next + buttons.length) % buttons.length]
    button.focus()
    button.click()
}

function WalletButton() {
    const mode = useWallet(state => state.mode)
    const balance = useWallet(state => state.balance)
    if (mode === "direct") return null
    if (mode !== "shekels") return <button type="button" className="button button-mini button-secondary shop-wallet"
                                           disabled={mode === "loading"}
                                           title={mode === "error" ? t("wallet.loadError") : undefined}
                                           onClick={() => useWallet.getState().refresh()}>
        {t(mode === "loading" ? "common.loading" : "common.retry")}
    </button>
    return <button type="button" className="pill pill-shekels shop-wallet" title={t("wallet.open")}
                   aria-label={balance === undefined ? t("wallet.open") : undefined}
                   onClick={event => {
                       event.currentTarget.focus({preventScroll: true})
                       useWallet.getState().open()
                   }}>
        {balance === undefined ? <><ShekelIcon/><span className="pill-number">{t("wallet.title")}</span></> : <>
            <span className="sr-only">{t("wallet.open")}</span>
            <ShekelAmount amount={balance}/>
        </>}
        <span className="shop-wallet-plus" aria-hidden="true">
            <svg viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg>
        </span>
    </button>
}

// Keep the category switcher beside the title, outside the scrolling stage. The balance belongs to a player,
// never to the shop's loading state. A collection opens only when the game actually has one to show.
export default function ShopPanel({backend, onClose, collection}: ShopPanelProps) {
    const entry = useShopPanel((state) => state.entry)
    const panel = useShopDisplay<HTMLDivElement>("visit", {entry})
    const selected = useShopPanel((state) => state.tab)
    const setTab = useShopPanel((state) => state.show)
    const [name, setName] = useState("")
    const tab = !collection && selected === "collection" ? "flagTime" : selected
    const balance = useCoins((coins) => coins.balance)
    const held = useFlagSubmissions((store) => store.credits.length)
    const tabsId = useId()
    const title = useRef<HTMLHeadingElement>(null)
    const head = useRef<HTMLDivElement>(null)
    useFitSteps(title, TITLE_STEPS, TITLE_FIT)
    useFitSteps(head, HEAD_STEPS, HEAD_FIT)
    useModalDialog(panel, onClose)
    usePanelSound()

    useEffect(() => {
        panel.current?.querySelector<HTMLButtonElement>('[role="tab"][aria-selected="true"]')?.focus()
        useShop.getState().refresh()
        useFlagSubmissions.getState().refresh()
    }, [panel])

    const tabButton = (value: ShopTab, label: string, icon?: ReactNode, badge = 0) =>
        <button type="button"
                role="tab"
                id={`${tabsId}-${value}`}
                tabIndex={tab === value ? 0 : -1}
                aria-selected={tab === value}
                aria-controls={`${tabsId}-panel`}
                className="segment shop-panel-tab"
                onClick={event => {
                    event.currentTarget.focus({preventScroll: true})
                    setTab(value)
                }}>
            {icon}
            <span className="shop-panel-tab-name">{label}</span>
            {badge > 0 && <span className="shop-panel-tab-badge" aria-hidden="true">{badge}</span>}
        </button>

    return createPortal(
        // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
        <div className="modal shop-backdrop" onClick={(event) => {
            if (event.target === event.currentTarget) onClose()
        }}>
            <div className="modal-content panel shop-panel" role="dialog" aria-modal="true" tabIndex={-1}
                 ref={panel} aria-labelledby={tabsId}>
                <div className="shop-panel-head" ref={head}>
                    <h2 id={tabsId} className="display-m" ref={title}>
                        <img src="/static/logo-planet.svg" width={36} height={36} alt=""/>
                        <span>{t("shop.title")}</span>
                    </h2>
                    <div className="segments shop-panel-tabs" role="tablist" tabIndex={-1} aria-label={t("shop.title")} onKeyDown={navigateTabs}>
                        {tabButton("flagTime", t("flagSubmission.yours"),
                            <span className="shop-panel-tab-icon" aria-hidden="true"><Art name="flag" size={24}/></span>, held)}
                        {collection && tabButton("collection", collection.label)}
                        {tabButton("items", t("shop.section.bonuses"),
                            <span className="shop-panel-tab-icon" aria-hidden="true"><BonusIcon kind="bomb"/></span>)}
                    </div>
                    {balance !== undefined && <CoinAmount count={balance} className="pill pill-coins shop-panel-balance"/>}
                    <WalletButton/>
                    <button className="icon-button shop-panel-close" type="button" aria-label={t("common.close")} onClick={onClose}>
                        <CloseIcon/>
                    </button>
                </div>
                <ScrollArea key={tab} className="shop-panel-scroll">
                    <div role="tabpanel" id={`${tabsId}-panel`} aria-labelledby={`${tabsId}-${tab}`} className="shop-panel-body">
                        {tab === "items" && <div className="shop-supplies">
                            <p className="shop-supplies-earn">{t("shop.world.coins")}</p>
                            <OfferShelf backend={backend}/>
                        </div>}
                        {tab === "flagTime" && <FlagWorld backend={backend} name={name} onName={setName} onClose={onClose}/>}
                        {tab === "collection" && collection?.content}
                    </div>
                </ScrollArea>
            </div>
        </div>,
        document.body,
    )
}
