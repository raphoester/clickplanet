import {useEffect} from "react"
import {FlagMission, FlagMissionOrder, Mission, MissionOrder} from "../../backends/missions.ts"
import {timeLeft, xpOf} from "../../domain/missions.ts"
import {MissionTarget, targetOf} from "../../domain/missionTargets.ts"
import {t, translator} from "../../i18n/page.ts"
import {TargetIcon} from "@clickplanet/ui/icons.tsx"
import {useNow} from "../season/useNow.ts"
import {partsOf} from "./orderParts.tsx"
import {useLevel} from "../level/levelStore.ts"
import {MissionCoins} from "../coins/Coins.tsx"
import {useMissions} from "./missionsStore.ts"
import {useSeenMissions} from "./seenMissionsStore.ts"
import "./Missions.css"

export type MissionsPlaceProps = {
    onSignIn?: () => void
    onGo?: (target: MissionTarget) => void
}

export default function MissionsPlace({onSignIn, onGo}: MissionsPlaceProps) {
    const state = useMissions((missions) => missions.state)
    const now = useNow()
    const markSeen = useSeenMissions((seenMissions) => seenMissions.markSeen)

    useEffect(() => {
        if (state.kind === "ready") markSeen(state.day.missions)
    }, [state, markSeen])

    if (state.kind === "loading") return <p className="missions-text" role="status">{t("common.loading")}</p>
    if (state.kind === "failed") return <p className="missions-text" role="alert">{t("mission.loadFailed")}</p>
    if (state.day.missions.length === 0 && !state.day.flagMission) return onSignIn
        ? <div className="missions">
            <p className="missions-text">{t("mission.signInForMissions")}</p>
            <button type="button" className="button missions-sign-in" onClick={onSignIn}>{t("common.signIn")}</button>
        </div>
        : <p className="missions-text">{t("mission.none")}</p>

    return <div className="missions">
        {state.day.paused && <p className="missions-left">{t("mission.paused")}</p>}
        {!state.day.paused && state.day.nextAt !== undefined &&
            <p className="missions-left">{t("mission.nextIn", {time: translator().countdown(timeLeft(state.day.nextAt, now), 2)})}</p>}
        {state.day.flagMission && <FlagMissionRow mission={state.day.flagMission} onGo={onGo}/>}
        <ol className="missions-list">
            {state.day.missions.map((mission) => <MissionRow key={mission.id} mission={mission} onSignIn={onSignIn} onGo={onGo}/>)}
        </ol>
    </div>
}

function FlagMissionRow({mission, onGo}: {mission: FlagMission, onGo?: (target: MissionTarget) => void}) {
    const parts = partsOf(mission.order)

    return <section className={`panel-box mission${mission.done ? " mission--paid" : ""}`}
                    aria-label={t("mission.flagMission")}>
        <p className="mission-kicker">{t("mission.flagMission")}</p>
        <div className="mission-head">
            <span className="mission-order">{parts.line}</span>
            <span className="mission-reward mission-points">{t("mission.flagPoints", {points: mission.points})}</span>
        </div>
        <div className="mission-foot">
            {parts.progress}
            {mission.done
                ? <span className="chip mission-done">{t("mission.done")}</span>
                : <GoButton order={mission.order} onGo={onGo}/>}
        </div>
    </section>
}

type MissionRowProps = {
    mission: Mission
    onSignIn?: () => void
    onGo?: (target: MissionTarget) => void
}

function MissionRow({mission, onSignIn, onGo}: MissionRowProps) {
    const parts = partsOf(mission.order)
    const xp = useLevel((level) => xpOf(mission.order, level.missionRates))

    return <li className={`panel-box mission${mission.paid ? " mission--paid" : ""}`}>
        <div className="mission-head">
            <span className="mission-order">{parts.line}</span>
            <span className="mission-rewards">
                {xp !== undefined && <span className="mission-reward mission-points">{t("mission.xp", {xp})}</span>}
                <MissionCoins order={mission.order}/>
            </span>
        </div>
        <div className="mission-foot">
            {parts.progress}
            {mission.done
                ? (!mission.paid && onSignIn
                    ? <button type="button" className="button button-mini" onClick={onSignIn}>{t("mission.signInToGetIt")}</button>
                    : <span className="chip mission-done">{t("mission.done")}</span>)
                : <GoButton order={mission.order} onGo={onGo}/>}
        </div>
    </li>
}

function GoButton({order, onGo}: {order: MissionOrder | FlagMissionOrder, onGo?: (target: MissionTarget) => void}) {
    const target = targetOf(order)
    if (!target || !onGo) return null

    return <button type="button" className="button button-mini button-secondary mission-go" onClick={() => onGo(target)}>
        <TargetIcon size={16}/>
        {t("mission.go")}
    </button>
}
