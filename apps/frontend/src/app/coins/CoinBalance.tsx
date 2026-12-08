import {t, translator} from "../../i18n/page.ts"
import ShopPanel from "../shop/ShopPanel.tsx"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import {CoinIcon} from "./Coins.tsx"
import {CoinsBackend, useCoins} from "./coinsStore.ts"
import "./Coins.css"

// The signed-in player's coins, on the dock beside its level, which open the shop. Nothing for a guest, or before the
// read.
export default function CoinBalance({backend}: {backend: CoinsBackend}) {
    const balance = useCoins((coins) => coins.balance)
    const open = useShopPanel((panel) => panel.shown)
    const show = useShopPanel((panel) => panel.show)
    const close = useShopPanel((panel) => panel.close)
    if (balance === undefined) return null

    return <>
        <button type="button"
                className="chip coin-balance"
                aria-haspopup="dialog"
                aria-label={t("coin.count", {count: balance})}
                onClick={() => show("items")}>
            <span aria-hidden="true">{translator().number(balance)}</span>
            <CoinIcon/>
        </button>
        {open && <ShopPanel backend={backend} onClose={close}/>}
    </>
}
