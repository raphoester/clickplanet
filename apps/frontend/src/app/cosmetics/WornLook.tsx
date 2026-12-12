import type {ReactNode} from "react"
import type {NameColor} from "../../backends/player.ts"
import {t, translator} from "../../i18n/page.ts"
import WornTitle from "../badges/WornTitle.tsx"
import {authorStyle} from "../chat/authorStyle.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {TagContents} from "../tags/PlayerTag.tsx"
import {NameplateArt, ProfileArt, SupporterPin} from "./art"
import {nameOf} from "./collection/catalog.ts"
import ItemLink from "./ItemLink.tsx"
import {useWornIdentity} from "./useWornIdentity.ts"
import "./WornLook.css"

type Props = {
    accountId: string
    name: string
    color?: NameColor
    countryId: string
    entry?: "tag" | "profile"
    own?: boolean
    onClose: () => void
    children?: ReactNode
}

// The phone's plain name goes in children. Keep it when only a pin is worn or there is nothing to show.
export default function WornLook({accountId, name, color, countryId, entry = "profile", own, onClose, children}: Props) {
    const {nameplate, frame, badge} = useWornIdentity(accountId)
    const season = badge?.slice(6)
    const link = {entry, own, onClose}
    const player = {name, color, guest: false}
    const pieces = [nameplate, frame].flatMap(id => id ? [nameOf(id)] : [])

    return <>
        {!frame && !nameplate && children}
        {(frame || nameplate || badge) && <div className="worn-look">
            {pieces.length > 0 && <div className="worn-identity" role="group"
                                       aria-label={t("collection.nowWearing", {item: translator().list(pieces)})}>
                <ProfileArt design={frame ?? ""}>
                    {frame && nameplate
                        ? <span className="click-plate player-tag">
                            <TagContents accountId={accountId} countryId={countryId} player={player} design={nameplate}/>
                        </span>
                        : <NameplateArt design={nameplate ?? ""} size="showcase">
                            <CountryFlag code={countryId}/>
                            <WornTitle accountId={accountId} size={20}/>
                            <bdi style={authorStyle(player)}>{name}</bdi>
                        </NameplateArt>}
                </ProfileArt>
            </div>}
            {season && <span className="worn-supporter">
                <SupporterPin season={season}/>{nameOf(`supporter.${season}`)}
            </span>}
            <div className="worn-links">
                {nameplate && <ItemLink itemId={nameplate} {...link}/>}
                {frame && <ItemLink itemId={frame} {...link}/>}
                {badge && <ItemLink itemId={badge} {...link}/>}
            </div>
        </div>}
        {own && countryId === "pl" && nameplate !== "nameplate.pl" && frame !== "frame.pl" &&
            <ItemLink itemId="nameplate.pl" entry="country" onClose={onClose}><CountryFlag code={countryId}/></ItemLink>}
    </>
}
