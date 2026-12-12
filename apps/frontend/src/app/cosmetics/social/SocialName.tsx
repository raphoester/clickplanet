import {memo} from "react"
import {NameplateArt} from "../art"
import {useWornIdentity} from "../useWornIdentity.ts"
import "./SocialName.css"

export default function SocialName({accountId, name}: {accountId?: string, name: string}) {
    const {frame} = useWornIdentity(accountId)
    // Keep the text node in the live chat log when the appearance arrives.
    return <span className={frame ? "social-name" : undefined}>
        {frame && <Frame design={frame}/>}
        <bdi>{name}</bdi>
    </span>
}

const Frame = memo(function Frame({design}: {design: string}) {
    return <NameplateArt design={design} size="tag">{null}</NameplateArt>
})
