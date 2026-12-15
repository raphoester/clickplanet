import {authorStyle} from "../chat/authorStyle.ts"
import {truncate} from "../truncate.ts"
import {nameOf, paintOf} from "./nameplate.ts"
import {useNameplate} from "./nameplatesStore.ts"

// An account's name in its color, read by its id from the nameplates: nothing until it is read.
export default function PlayerName({accountId, className, max, ownDirection}: {accountId: string, className: string, max?: number, ownDirection?: boolean}) {
    const nameplate = useNameplate(accountId)
    const name = nameOf(nameplate)

    return <span className={className} style={authorStyle(paintOf(nameplate))} title={name} dir={ownDirection ? "auto" : undefined}>
        {max === undefined ? name : truncate(name, max)}
    </span>
}
