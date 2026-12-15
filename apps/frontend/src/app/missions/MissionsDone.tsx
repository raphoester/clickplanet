import {Mission, MissionRates} from "../../backends/missions.ts"
import {xpOf} from "../../domain/missions.ts"
import {t} from "../../i18n/page.ts"
import {usePassingAward} from "../bonus/usePassingAward.ts"
import {useLevel} from "../level/levelStore.ts"
import {MissionCoins} from "../coins/Coins.tsx"
import {useMissions} from "./missionsStore.ts"
import {partsOf} from "./orderParts.tsx"
import "../bonus/BonusAward.css"
import "./Missions.css"

export default function MissionsDone() {
    const paid = useMissions((missions) => missions.paid)
    const rates = useLevel((level) => level.missionRates)
    const dismissPaid = useMissions((missions) => missions.dismissPaid)

    return paid ? <Card missions={paid} rates={rates} onDone={dismissPaid}/> : null
}

type CardProps = {
    missions: readonly Mission[]
    rates: MissionRates
    onDone: () => void
}

function Card({missions, rates, onDone}: CardProps) {
    usePassingAward(onDone, missions)

    return <div className="bonus-award missions-done-award" role="status" aria-live="polite">
        <div className="bonus-award-card panel missions-done-card">
            <strong className="bonus-award-title display-m missions-done-title">
                {t("mission.missionsDone", {count: missions.length})}
            </strong>
            <ul className="missions-done">
                {missions.map((mission) => {
                    const xp = xpOf(mission.order, rates)
                    return <li key={mission.id} className="panel-box missions-done-row">
                        <span className="missions-done-order">{partsOf(mission.order).line}</span>
                        <span className="mission-rewards">
                            {xp !== undefined && <span className="chip chip-display chip-xp mission-reward">{t("mission.xp", {xp})}</span>}
                            <MissionCoins order={mission.order}/>
                        </span>
                    </li>
                })}
            </ul>
        </div>
    </div>
}
