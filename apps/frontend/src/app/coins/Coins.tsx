import {MissionOrder} from "../../backends/missions.ts"
import {coinsOf} from "../../domain/coins.ts"
import {t, translator} from "../../i18n/page.ts"
import {useCoins} from "./coinsStore.ts"
import "./Coins.css"

export function CoinIcon() {
    return <span className="coin-icon" aria-hidden="true"/>
}

type CoinAmountProps = {
    count: number
    // Signed, as a reward is: "+12".
    gain?: boolean
    className?: string
}

export function CoinAmount({count, gain = false, className}: CoinAmountProps) {
    const shown = translator().number(count, gain ? {signDisplay: "always"} : undefined)
    return <span className={className ? `coin-amount ${className}` : "coin-amount"}
                 role="img"
                 aria-label={t("coin.count", {count})}>
        <span aria-hidden="true">{shown}</span>
        <CoinIcon/>
    </span>
}

// The signed-in player's coins, on the dock beside its level. Nothing for a guest, or before the read.
export function CoinBalance() {
    const balance = useCoins((coins) => coins.balance)
    if (balance === undefined) return null

    return <CoinAmount count={balance} className="chip coin-balance"/>
}

// What a mission pays in coins. Nothing when its kind pays XP alone, or while the rates are not read.
export function MissionCoins({order}: {order: MissionOrder}) {
    const coins = useCoins((store) => coinsOf(order.goal, store.rates[order.kind]))
    if (coins === undefined) return null

    return <CoinAmount count={coins} gain className="mission-reward mission-points"/>
}
