import type {CSSProperties} from "react"
import "@clickplanet/globe/clickPlates.css"
import "../tags/PlayerTag.css"
import {EmoteArt, NameplateArt, ProfileArt, SupporterPin} from "./art/index.ts"
import type {CollectionArt, CollectionPlayer} from "./collection/index.ts"
import "./renderArt.css"

const reactions = [0, 1, 2, 3] as const

// The map pill must have the same direct flex children and width limit as PlayerTag.
export function renderArt({player, itemId, size}: CollectionArt) {
    const small = size === "thumbnail"
    if (itemId.startsWith("nameplate.")) {
        if (size === "tag") return <span className="click-plate player-tag collection-tag">
            <NameplateArt design={itemId} size="tag">
                <span className="player-tag-flag">{player.flag}</span>
                {player.earnedTitle}
                <bdi className="player-tag-name" style={player.nameStyle}>{player.displayName}</bdi>
            </NameplateArt>
        </span>
        return <NameplateArt design={itemId} size="showcase">
            {small ? player.flag : wearer(player)}
        </NameplateArt>
    }
    if (itemId.startsWith("frame.")) return <ProfileArt design={itemId}>
        {small ? player.flag : wearer(player)}
    </ProfileArt>
    if (itemId.startsWith("emotes.")) return small ? <EmoteArt design={itemId} reaction={0}/> :
        <span className="collection-emotes">
            {reactions.map(reaction => <EmoteArt key={reaction} design={itemId} reaction={reaction}/>)}
        </span>
    if (itemId.startsWith("badge.")) return <SupporterPin season={itemId.slice("badge.".length)}/>
    return null
}

function wearer({displayName, flag, earnedTitle}: CollectionPlayer) {
    const length = Array.from(displayName).length
    return <span className="collection-wearer" data-length={length > 14 ? "long" : length > 7 ? "medium" : "short"}
                 style={{"--wearer-length": length} as CSSProperties}>
        <span className="collection-insignia">{flag}{earnedTitle}</span>
        <bdi>{displayName}</bdi>
    </span>
}
