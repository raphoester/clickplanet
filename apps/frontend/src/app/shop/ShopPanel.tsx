import {ReactNode, useId, useState} from "react"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {t} from "../../i18n/page.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import BonusIcon from "@clickplanet/ui/BonusIcon.tsx"
import Modal from "../components/Modal.tsx"
import {FlagIcon} from "@clickplanet/ui/icons.tsx"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import FlagTimeTab from "./FlagTimeTab.tsx"
import OfferShelf from "./OfferShelf.tsx"
import {ShopTab, useShopPanel} from "./shopPanelStore.ts"
import "../level/Level.css"
import "./ShopPanel.css"

type ShopPanelProps = {
    backend: CoinsBackend
    onClose: () => void
}

// The shop: a tab for each kind of thing a player buys, the balance beside them. Items are the bonuses and the streak
// freezes, a card each; flag time is held by the flags module until its player uses it on a flag.
export default function ShopPanel({backend, onClose}: ShopPanelProps) {
    const [tab, setTab] = useState<ShopTab>(useShopPanel.getState().tab)
    const balance = useCoins((coins) => coins.balance)
    const held = useFlagSubmissions((store) => creditsByPeriod(store.credits).reduce((sum, {count}) => sum + count, 0))
    const tabsId = useId()

    const tabButton = (value: ShopTab, label: string, icon: ReactNode, badge = 0) =>
        <button type="button"
                role="tab"
                id={`${tabsId}-${value}`}
                aria-selected={tab === value}
                aria-controls={`${tabsId}-panel`}
                className="shop-panel-tab"
                onClick={() => setTab(value)}>
            {icon}
            <span className="shop-panel-tab-name">{label}</span>
            {badge > 0 && <span className="shop-panel-tab-badge" aria-hidden="true">{badge}</span>}
        </button>

    return <Modal title={t("shop.title")} className="shop-panel" onClose={onClose}>
        <div className="shop-panel-head">
            <div className="shop-panel-tabs" role="tablist" aria-label={t("shop.title")}>
                {tabButton("items", t("shop.section.bonuses"),
                    <span className="shop-panel-tab-icon shop-panel-tab-icon--bonuses" aria-hidden="true"><BonusIcon kind="bomb"/></span>)}
                {tabButton("flagTime", t("shop.section.flagTime"),
                    <span className="shop-panel-tab-icon shop-panel-tab-icon--flag" aria-hidden="true"><FlagIcon size={16}/></span>, held)}
            </div>
            {balance !== undefined && <CoinAmount count={balance} className="chip shop-panel-balance"/>}
        </div>
        <div role="tabpanel" id={`${tabsId}-panel`} aria-labelledby={`${tabsId}-${tab}`} className="shop-panel-body">
            {tab === "items"
                ? <OfferShelf backend={backend}/>
                : <FlagTimeTab backend={backend} onUse={onClose}/>}
        </div>
    </Modal>
}
