import {t} from "../../i18n/page.ts"
import {nameOf} from "../cosmetics/collection/catalog.ts"
import {discover, useDiscoverable} from "../cosmetics/discover.ts"
import {useWornIdentity} from "../cosmetics/useWornIdentity.ts"
import {useCountry} from "../countryStore.ts"
import {useNameplates} from "../nameplates/nameplatesStore.ts"
import {TagContents} from "./PlayerTag.tsx"

// A sample in the dock, never a plate on the globe. The level and coins have first claim on the space.
export default function DockTag() {
    const accountId = useNameplates(store => store.ownAccountId)
    return accountId ? <OwnTag accountId={accountId}/> : null
}

function OwnTag({accountId}: {accountId: string}) {
    const player = useNameplates(store => store.nameplates[accountId])
    const countryId = useCountry(store => store.country.code)
    const {nameplate} = useWornIdentity(accountId)
    const available = useDiscoverable(nameplate)
    if (!player || player.guest || !nameplate) return null

    const tag = <TagContents accountId={accountId} countryId={countryId} player={player} design={nameplate}/>
    const label = t("player.viewItem", {item: nameOf(nameplate)})
    return available
        ? <button type="button" className="click-plate player-tag dock-tag" aria-haspopup="dialog"
                  aria-label={label} title={label} onClick={() => discover(nameplate, "profile")}>{tag}</button>
        : <span className="click-plate player-tag dock-tag">{tag}</span>
}
