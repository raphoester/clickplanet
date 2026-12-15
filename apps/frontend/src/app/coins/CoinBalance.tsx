import {t, translator} from "../../i18n/page.ts"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import {CoinIcon} from "./Coins.tsx"
import {useCoins} from "./coinsStore.ts"
import "./Coins.css"

// The signed-in player's coins, on the dock beside its level, which open the shop. Nothing for a guest, or before the
// read.
export default function CoinBalance() {
    const balance = useCoins((coins) => coins.balance)
    const show = useShopPanel((panel) => panel.show)
    if (balance === undefined) return null

    return <button type="button"
            className="pill pill-coins coin-balance"
            aria-haspopup="dialog"
            aria-label={t("coin.count", {count: balance})}
            onClick={() => show("items")}>
        <CoinIcon/>
        <span className="pill-number" aria-hidden="true">{translator().number(balance)}</span>
    </button>
}
