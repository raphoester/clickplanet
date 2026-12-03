import {ReactNode, useId, useState} from "react"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {t} from "../../i18n/page.ts"
import BonusIcon from "../components/BonusIcon.tsx"
import Modal from "../components/Modal.tsx"
import {FlagIcon} from "../components/icons.tsx"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import BonusShelf from "./BonusShelf.tsx"
import {CoinAmount} from "./Coins.tsx"
import {CoinsBackend, useCoins} from "./coinsStore.ts"
import FlagTimeTab from "./FlagTimeTab.tsx"
import "../level/Level.css"
import "./CoinShop.css"

export type ShopTab = "bonuses" | "flagTime"

type CoinShopProps = {
    backend: CoinsBackend
    onClose: () => void
    tab?: ShopTab
}

// What a signed-in player buys with its coins, a tab for each kind of thing: the bonuses, and flag time.
export default function CoinShop({backend, onClose, tab: opened = "bonuses"}: CoinShopProps) {
    const [tab, setTab] = useState<ShopTab>(opened)
    const balance = useCoins((coins) => coins.balance)
    const held = useFlagSubmissions((store) => creditsByPeriod(store.credits).reduce((sum, {count}) => sum + count, 0))
    const tabsId = useId()

    const tabButton = (value: ShopTab, label: string, icon: ReactNode, badge = 0) =>
        <button type="button"
                role="tab"
                id={`${tabsId}-${value}`}
                aria-selected={tab === value}
                aria-controls={`${tabsId}-panel`}
                className="coin-shop-tab"
                onClick={() => setTab(value)}>
            {icon}
            <span className="coin-shop-tab-name">{label}</span>
            {badge > 0 && <span className="coin-shop-tab-badge" aria-hidden="true">{badge}</span>}
        </button>

    return <Modal title={t("coinShop.title")} className="coin-shop" onClose={onClose}>
        <div className="coin-shop-head">
            <div className="coin-shop-tabs" role="tablist" aria-label={t("coinShop.title")}>
                {tabButton("bonuses", t("coinShop.bonuses"),
                    <span className="coin-shop-tab-icon coin-shop-tab-icon--bonuses" aria-hidden="true"><BonusIcon kind="bomb"/></span>)}
                {tabButton("flagTime", t("coinShop.flagTime"),
                    <span className="coin-shop-tab-icon coin-shop-tab-icon--flag" aria-hidden="true"><FlagIcon size={16}/></span>, held)}
            </div>
            {balance !== undefined && <CoinAmount count={balance} className="chip coin-shop-balance"/>}
        </div>
        <div role="tabpanel" id={`${tabsId}-panel`} aria-labelledby={`${tabsId}-${tab}`} className="coin-shop-panel">
            {tab === "bonuses"
                ? <BonusShelf backend={backend}/>
                : <FlagTimeTab backend={backend} onUse={onClose}/>}
        </div>
    </Modal>
}
