import {useEffect, useRef} from "react"
import {FlagMission, FlagMissionOrder, Mission, MissionOrder} from "../../backends/missions.ts"
import {timeLeft, xpOf} from "../../domain/missions.ts"
import {MissionTarget, targetOf} from "../../domain/missionTargets.ts"
import {t, translator} from "../../i18n/page.ts"
import {CheckIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import {useNow} from "../season/useNow.ts"
import {partsOf} from "./orderParts.tsx"
import {useLevel} from "../level/levelStore.ts"
import {MissionCoins} from "../coins/Coins.tsx"
import {useMissions} from "./missionsStore.ts"
import {useSeenMissions} from "./seenMissionsStore.ts"
import {useFitText} from "../hud/useFitText.ts"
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
    if (state.day.missions.length === 0 && !state.day.flagMission) return <div className="missions missions-empty">
        <Art name="target" size={72}/>
        <p className="missions-text">{onSignIn ? t("mission.signInForMissions") : t("mission.none")}</p>
        {onSignIn && <button type="button" className="button button-action" onClick={onSignIn}>{t("common.signIn")}</button>}
    </div>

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

const TAG_STEPS = ["mission-hero-tag--s", "mission-hero-tag--wrap"] as const

function FlagMissionRow({mission, onGo}: {mission: FlagMission, onGo?: (target: MissionTarget) => void}) {
    const parts = partsOf(mission.order)
    const tag = useRef<HTMLSpanElement>(null)
    useFitText(tag, TAG_STEPS)

    return <section className={`prism mission-hero${mission.done ? " mission--paid" : ""}`}
                    aria-label={t("mission.flagMission")}>
        <span ref={tag} className="display mission-hero-tag" aria-hidden="true">{t("mission.flagMission")}</span>
        <span className="burst mission-hero-points">{t("mission.flagPoints", {points: mission.points})}</span>
        <div className="prism-in halftone mission-hero-in">
            <span className="mission-hero-rays" aria-hidden="true"/>
            <p className="mission-hero-order">{parts.line}</p>
            <div className="mission-hero-foot">
                <div className="mission-progress-block">{parts.progress}</div>
                {mission.done ? <DoneMark/> : <GoButton order={mission.order} onGo={onGo} big/>}
            </div>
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
        <div className="mission-main">
            <div className="mission-body">
                <span className="mission-order">{parts.line}</span>
                <div className="mission-foot">
                    <span className="mission-rewards">
                        {xp !== undefined && <span className="chip chip-display chip-xp mission-reward">{t("mission.xp", {xp})}</span>}
                        <MissionCoins order={mission.order}/>
                    </span>
                </div>
            </div>
        </div>
        {mission.done
            ? (!mission.paid && onSignIn
                ? <button type="button" className="button button-mini button-action mission-go mission-sign-in" onClick={onSignIn}>{t("mission.signInToGetIt")}</button>
                : <DoneMark/>)
            : <GoButton order={mission.order} onGo={onGo}/>}
        <span className="mission-track">{parts.progress}</span>
    </li>
}

// Done is progress paid out: a reward's plate with a tick, never the colour of a thing to press.
function DoneMark() {
    return <span className="chip chip-display chip-gold mission-done"><CheckIcon size={14}/>{t("mission.done")}</span>
}

function GoButton({order, onGo, big = false}: {order: MissionOrder | FlagMissionOrder, onGo?: (target: MissionTarget) => void, big?: boolean}) {
    const target = targetOf(order)
    if (!target || !onGo) return null

    return <button type="button"
                   className={`button button-action mission-go${big ? " mission-go--big" : " button-mini"}`}
                   onClick={() => onGo(target)}>
        {t("mission.go")}
    </button>
}
