import type {ReactNode} from "react"
import type {NameColor} from "../../backends/player.ts"
import {t, translator} from "../../i18n/page.ts"
import WornTitle from "../badges/WornTitle.tsx"
import {authorStyle} from "../chat/authorStyle.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {ProfileArt, SupporterPin} from "./art"
import {renderArt} from "./renderArt.tsx"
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
    const player = {
        displayName: name,
        flag: <CountryFlag code={countryId}/>,
        earnedTitle: <WornTitle accountId={accountId} size={20}/>,
    }
    const pieces = [nameplate, frame].flatMap(id => id ? [nameOf(id)] : [])

    return <>
        {!frame && !nameplate && children}
        {(frame || nameplate || badge) && <div className="worn-look">
            {pieces.length > 0 && <div className="worn-identity" role="group" style={authorStyle({color, guest: false})}
                                       aria-label={t("collection.nowWearing", {item: translator().list(pieces)})}>
                {nameplate ? <ProfileArt design={frame ?? ""}>
                    {renderArt({player, itemId: nameplate, size: "showcase"})}
                </ProfileArt> : frame && renderArt({player, itemId: frame, size: "showcase"})}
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
