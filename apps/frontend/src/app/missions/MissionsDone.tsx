import {Mission} from "../../backends/missions.ts"
import {t} from "../../i18n/page.ts"
import {usePassingAward} from "../bonus/usePassingAward.ts"
import MissionRewards from "./MissionRewards.tsx"
import {useMissions} from "./missionsStore.ts"
import {partsOf} from "./orderParts.tsx"
import "../bonus/BonusAward.css"
import "./Missions.css"

export default function MissionsDone() {
    const paid = useMissions((missions) => missions.paid)
    const dismissPaid = useMissions((missions) => missions.dismissPaid)

    return paid ? <Card missions={paid} onDone={dismissPaid}/> : null
}

type CardProps = {
    missions: readonly Mission[]
    onDone: () => void
}

function Card({missions, onDone}: CardProps) {
    usePassingAward(onDone, missions)

    return <div className="bonus-award missions-done-award" role="status" aria-live="polite">
        <div className="bonus-award-card panel missions-done-card">
            <strong className="bonus-award-title display-m missions-done-title">
                {t("mission.missionsDone", {count: missions.length})}
            </strong>
            <ul className="missions-done">
                {missions.map((mission) => <li key={mission.id} className="panel-box missions-done-row">
                    <span className="missions-done-order">{partsOf(mission.order).line}</span>
                    <MissionRewards order={mission.order}/>
                </li>)}
            </ul>
        </div>
    </div>
}
