import {MissionSlate} from "../../backends/missions.ts"
import {missionsOnTile} from "../../domain/missionTargets.ts"
import {authorStyle} from "../chat/authorStyle.ts"
import AdminCrown from "../components/AdminCrown.tsx"
import CountryFlag from "../components/CountryFlag.tsx"
import {useDiscoverable} from "../cosmetics/discover.ts"
import {hasCaptureEffect} from "../cosmetics/effects/captureEffect.ts"
import {HolderEffect} from "../cosmetics/effects/HolderEffect.tsx"
import {useWornCosmetics} from "../cosmetics/wornStore.ts"
import MissionsHere from "../missions/MissionsHere.tsx"
import PointerCard from "../components/PointerCard.tsx"
import Streak from "../badges/Streak.tsx"
import WornTitle from "../badges/WornTitle.tsx"
import {truncate} from "../truncate.ts"
import {t, translator} from "../../i18n/page.ts"
import GuestMedal from "./GuestMedal.tsx"
import {useBadge} from "../badges/badgesStore.ts"
import {metalOf} from "../titles/titleArt.ts"
import {usePlayerCard} from "./playerCardStore.ts"
import {HolderShown} from "./tileHolderStore.ts"
import "./PlayerCard.css"
import "./HolderCard.css"

const NAME_MAX_LENGTH = 18
const FLAGS_SHOWN = 3

export type HolderCardProps = {
    holder: HolderShown
    missions?: MissionSlate
    now?: number
    onHold: (held: boolean) => void
    onClose: () => void
}

export default function HolderCard({holder, missions, now = Date.now(), onHold, onClose}: HolderCardProps) {
    const {line, playsFor, mine, takenAt, point, touch} = holder
    const country = translator().country(line.countryCode)
    const name = line.name
    const openPlayer = usePlayerCard((card) => card.open)
    const worn = useWornCosmetics(line.guest ? undefined : line.accountId)
    const effect = hasCaptureEffect(worn.effect) ? worn.effect : undefined
    const discoverable = useDiscoverable(effect)
    const title = useBadge(line.guest ? "" : line.accountId)?.wornTitle
    const frame = title ? ` title-frame-${metalOf(title)}` : ""

    return <PointerCard point={point}
                        touch={touch}
                        label={name}
                        shape={effect && `${effect}-${discoverable}`}
                        className={`holder-card${frame}`}
                        style={authorStyle(line)}
                        onHold={onHold}
                        onClose={onClose}>
        <div className="holder-card-body">
            <div className="holder-card-main">
                {line.guest ? <GuestMedal size={48}/> : <WornTitle accountId={line.accountId} size={48}/>}
                <div className="holder-card-who">
                    <span className="holder-card-name">
                        {!line.guest && line.accountId
                            ? <button type="button"
                                      className="holder-card-name-text player-name-button"
                                      title={name}
                                      onClick={() => {
                                          onClose()
                                          openPlayer(line)
                                      }}>
                                {truncate(name, NAME_MAX_LENGTH)}
                            </button>
                            : <span className="holder-card-name-text" title={name}>{truncate(name, NAME_MAX_LENGTH)}</span>}
                        {line.admin && <AdminCrown/>}
                        <Streak accountId={line.accountId}/>
                    </span>
                    {line.guest && <span className="holder-card-guest">{t("player.guest")}</span>}
                    {playsFor.length > 0 && <span className="holder-card-flags" role="group" aria-label={t("player.foughtFor")}>
                        {playsFor.slice(0, FLAGS_SHOWN).map(({countryCode}) => {
                            const name = translator().country(countryCode)
                            return <span key={countryCode} role="img" aria-label={name} title={name}><CountryFlag code={countryCode}/></span>
                        })}
                    </span>}
                </div>
            </div>
            {effect && <HolderEffect key={effect} design={effect} discoverable={discoverable} mine={mine} onClose={onClose}/>}
            {missions && <MissionsHere missions={missionsOnTile(missions, holder.tile)}/>}
        </div>
        <p className="pointer-card-foot holder-card-take">
            <CountryFlag code={line.countryCode}/>
            {t(mine ? "holder.youTookIt" : "holder.tookIt", {country, ago: translator().ago(takenAt, now)})}
        </p>
    </PointerCard>
}
