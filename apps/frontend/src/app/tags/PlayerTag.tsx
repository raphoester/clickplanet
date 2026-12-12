import {authorStyle, type Painted} from "../chat/authorStyle.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import WornTitle from "../badges/WornTitle.tsx"
import {NameplateArt} from "../cosmetics/art"
import {useWornIdentity} from "../cosmetics/useWornIdentity.ts"
import {useNameplate} from "../nameplates/nameplatesStore.ts"
import "./PlayerTag.css"

type TagProps = {accountId: string, countryId: string}

export default function PlayerTag({accountId, countryId}: TagProps) {
    const player = useNameplate(accountId)
    const {nameplate} = useWornIdentity(player && !player.guest ? accountId : undefined)
    if (!player) return null

    return <TagContents accountId={accountId} countryId={countryId} player={player} design={nameplate}/>
}

type Contents = TagProps & {player: Painted & {name: string}, design?: string}

// Keep all three direct children of the measured pill. Only the absolute trim changes when a plate arrives.
export function TagContents({accountId, countryId, player, design}: Contents) {
    return <NameplateArt design={design ?? ""} size="tag">
        <span className="player-tag-flag"><CountryFlag code={countryId}/></span>
        <WornTitle accountId={accountId} size={14}/>
        <bdi className="player-tag-name" style={authorStyle(player)}>{player.name}</bdi>
    </NameplateArt>
}
