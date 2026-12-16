import {MissionOrder} from "../../backends/missions.ts"
import {xpOf} from "../../domain/missions.ts"
import {t} from "../../i18n/page.ts"
import {MissionCoins} from "../coins/Coins.tsx"
import {useLevel} from "../level/levelStore.ts"

// The list and the completion card show the same XP and coin amounts, in their balances' colours.
export default function MissionRewards({order}: {order: MissionOrder}) {
    const xp = useLevel((level) => xpOf(order, level.missionRates))

    return <span className="mission-rewards">
        {xp !== undefined && <span className="chip chip-display chip-xp mission-reward">{t("mission.xp", {xp})}</span>}
        <MissionCoins order={order}/>
    </span>
}
