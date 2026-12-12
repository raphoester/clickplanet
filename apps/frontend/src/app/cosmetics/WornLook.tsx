import type {ReactNode} from "react"
import type {NameColor} from "../../backends/player.ts"
import {t, translator} from "../../i18n/page.ts"
import WornTitle from "../badges/WornTitle.tsx"
import {authorStyle} from "../chat/authorStyle.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {SupporterPin} from "./art"
import {renderArt} from "./renderArt.tsx"
import {nameOf} from "./collection/catalog.ts"
import {useCosmetics} from "./cosmeticsStore.ts"
import ItemLink from "./ItemLink.tsx"
import {available} from "./offers.ts"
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
    const countryItem = useCosmetics(state => {
        if (!own || !countryId) return
        const set = state.offers.find(offer => offer.country === countryId && available(offer))
        if (!set || set.items.some(({itemId}) => itemId === nameplate || itemId === frame)) return
        return (set.items.find(item => item.slot === "nameplate") ?? set.items.find(item => item.slot === "frame"))?.itemId
    })
    const owned = useCosmetics(state => !!countryItem && state.collection === "ready" &&
        state.owned.some(({itemId}) => itemId === countryItem))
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
                {frame ? renderArt({player, itemId: frame, size: "showcase", companionPlate: nameplate})
                    : nameplate && renderArt({player, itemId: nameplate, size: "showcase"})}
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
        {countryItem && <ItemLink itemId={countryItem} entry="country" own={owned} onClose={onClose}>
            <CountryFlag code={countryId}/>
        </ItemLink>}
    </>
}
