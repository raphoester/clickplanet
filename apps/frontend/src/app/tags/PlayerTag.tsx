import {authorStyle} from "../chat/authorStyle.ts"
import WornTitle from "../badges/WornTitle.tsx"
import {nameOf, paintOf} from "../nameplates/nameplate.ts"
import {useNameplate} from "../nameplates/nameplatesStore.ts"
import "./PlayerTag.css"

// A player in small, for the map: the title it wears and its name in its color, as the chat draws them, read by its
// account id from the nameplates and the badges. Nothing until its name is read, and nothing for an account nobody can
// name. What a player may wear on its tag later (a frame, a cosmetic) goes here.
export default function PlayerTag({accountId}: {accountId: string}) {
    const nameplate = useNameplate(accountId)
    if (!nameplate) return null

    return <>
        <WornTitle accountId={accountId} size={14}/>
        <bdi className="player-tag-name" style={authorStyle(paintOf(nameplate))}>{nameOf(nameplate)}</bdi>
    </>
}
