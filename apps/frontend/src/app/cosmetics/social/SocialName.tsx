import {memo} from "react"
import {NameplateArt} from "../art"
import {useWornIdentity} from "../useWornIdentity.ts"
import "./SocialName.css"

export default function SocialName({accountId, name}: {accountId?: string, name: string}) {
    const {frame} = useWornIdentity(accountId)
    return frame ? <FramedName frame={frame} name={name}/> : name
}

// Keep reading the current appearance as the log redraws, but reuse the SVG until the frame changes.
const FramedName = memo(function FramedName({frame, name}: {frame: string, name: string}) {
    return <span className="social-name">
        <NameplateArt design={frame} size="tag"><bdi>{name}</bdi></NameplateArt>
    </span>
})
