import {useId, useState} from "react"
import {Me} from "../../backends/account.ts"
import {PlayerInfoBackend} from "../../backends/player.ts"
import LevelProgress from "../level/LevelProgress.tsx"
import TitleBanner from "../titles/TitleBanner.tsx"
import TitleEmblem from "../titles/TitleEmblem.tsx"
import TitleName from "../titles/TitleName.tsx"
import TrackPath from "../titles/TrackPath.tsx"
import {PlayerStats} from "../players/PlayerCard.tsx"
import {TakesByCountryFolds} from "../players/PlayerTakesByCountry.tsx"
import Fold from "../components/Fold.tsx"
import {usePlayerInfo} from "../players/usePlayerInfo.ts"
import {useOwnStreak} from "../badges/badgesStore.ts"
import {takenCount} from "../../domain/standings.ts"
import {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {useOwnTakes} from "../clicks/useAcceptedClicks.ts"
import FreezeOffer from "../streak/FreezeOffer.tsx"
import {sellsFreeze, useFreezeRevision} from "../streak/freezeStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {AccountStore} from "./accountStore.ts"
import {useTakesByCountry, useTitles} from "./useProgress.ts"
import {t} from "../../i18n/page.ts"

export type ProgressTabProps = {
    store: AccountStore
    me: Me
    stats?: {backend: PlayerInfoBackend, accountId: string}
    listenForClicks?: ListenForClicks
}

// The phone's You sheet. The desktop shows the same in ProfileModal, laid out for its room.
export default function ProgressTab({store, me, stats, listenForClicks}: ProgressTabProps) {
    const [titles, reread] = useTitles(store, me, listenForClicks)
    const taken = useTakesByCountry(store, me, listenForClicks)
    const [wearing, setWearing] = useState<string>()
    const labelId = useId()
    const revision = useFreezeRevision()

    if (titles.kind === "loading") return <p className="account-text" role="status">{t("common.loading")}</p>
    if (titles.kind === "failed") return <p className="account-failure" role="alert">{t("profile.titlesFailed")}</p>

    const {worn, wearable, tracks} = titles.dashboard
    const wear = (id: string) => {
        setWearing(id)
        store.wearTitle(id)
            .then(reread, (e) => console.error("Could not wear the title", e))
            .finally(() => setWearing(undefined))
    }

    const titlesBody = <>
        {wearable.length > 0 && <div className="account-wear">
            <span className="menu-label" id={labelId}>{t("profile.wearTitle")}</span>
            <div className="account-wear-options" role="radiogroup" aria-labelledby={labelId}>
                {wearable.map((title) => {
                    const checked = title.id === worn?.id
                    return <button key={title.id}
                                   type="button"
                                   role="radio"
                                   aria-checked={checked}
                                   className={checked ? "panel-box panel-box-picked account-wear-option" : "panel-box account-wear-option"}
                                   disabled={wearing !== undefined}
                                   onClick={() => {
                                       if (!checked) wear(title.id)
                                   }}>
                        <TitleEmblem title={title} size={44}/>
                        <TitleName className="account-wear-name" title={title}/>
                    </button>
                })}
            </div>
        </div>}

        {tracks.map((track) => <TrackPath key={track.id} track={track}/>)}
    </>

    return <div className="account-progress">
        {worn && <TitleBanner title={worn} compact/>}

        <LevelProgress/>

        {stats && <OwnStats key={stats.accountId + revision} {...stats} listenForClicks={listenForClicks}/>}

        <Fold title={t("profile.titles")} startOpen>{titlesBody}</Fold>

        {taken && <TakesByCountryFolds {...taken}/>}
    </div>
}

type OwnStatsProps = {
    backend: PlayerInfoBackend
    accountId: string
    listenForClicks?: ListenForClicks
}

function OwnStats({backend, accountId, listenForClicks}: OwnStatsProps) {
    const freeze = useWallet(sellsFreeze)
    const state = usePlayerInfo(backend, {accountId, guest: false}, freeze)
    const takes = useOwnTakes(listenForClicks)
    useOwnStreak(accountId, state.kind === "ready" ? state.info.streakCurrent : undefined)
    if (state.kind !== "ready") return null
    const info = state.info
    return <>
        <PlayerStats info={{...info, tilesTaken: info.tilesTaken + takenCount(takes)}} freezes={freeze ? undefined : info.freezesHeld}/>
        {freeze && <FreezeOffer stock={info}/>}
    </>
}
