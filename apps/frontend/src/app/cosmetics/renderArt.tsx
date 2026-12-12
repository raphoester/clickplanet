import type {CSSProperties} from "react"
import "@clickplanet/globe/clickPlates.css"
import "../tags/PlayerTag.css"
import {EmoteArt, NameplateArt, ProfileArt, SupporterPin} from "./art/index.ts"
import type {Emote} from "../chat/emotes.ts"
import type {CollectionArt, CollectionPlayer} from "./collection/index.ts"
import "./renderArt.css"

const reactions = [0, 1, 2, 3] as const

export type StageArt = CollectionArt & {companionPlate?: string, reaction?: Emote["reaction"]}

// The map pill must have the same direct flex children and width limit as PlayerTag.
export function renderArt({player, itemId, size, companionPlate, reaction}: StageArt) {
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
    if (itemId.startsWith("frame.")) {
        if (companionPlate && !small) return <span className="framed-plate" style={player.nameStyle}>
            <ProfileArt design={itemId}>
                <NameplateArt design={companionPlate} size="showcase">{wearer(player)}</NameplateArt>
            </ProfileArt>
        </span>
        return <ProfileArt design={itemId}>{small ? player.flag : wearer(player)}</ProfileArt>
    }
    if (itemId.startsWith("emotes.")) {
        if (small) return <EmoteArt design={itemId} reaction={0}/>
        if (reaction !== undefined) return chatSample(itemId, reaction, player)
        return <span className="collection-emotes">
            {reactions.map(index => <EmoteArt key={index} design={itemId} reaction={index}/>)}
        </span>
    }
    if (itemId.startsWith("badge.")) return <SupporterPin season={itemId.slice("badge.".length)}/>
    return null
}

// The message uses the chat's text size, balloon and author colours. It has no chat action or send handler.
function chatSample(design: string, reaction: Emote["reaction"], player: CollectionPlayer) {
    return <span className="collection-chat-sample">
        <EmoteArt design={design} reaction={reaction}/>
        <span className="chat-message" style={player.nameStyle}>
            <span className="chat-message-head">
                <span className="chat-message-country">{player.flag}</span>
                {player.earnedTitle}
                <bdi className="chat-message-author">{player.displayName}</bdi>
            </span>
            <span className="chat-message-line">
                <span className="chat-message-text"><EmoteArt design={design} reaction={reaction}/></span>
            </span>
        </span>
    </span>
}

function wearer({displayName, flag, earnedTitle}: CollectionPlayer) {
    const length = Array.from(displayName).length
    return <span className="collection-wearer" data-length={length > 14 ? "long" : length > 7 ? "medium" : "short"}
                 style={{"--wearer-length": length} as CSSProperties}>
        <span className="collection-insignia">{flag}{earnedTitle}</span>
        <bdi>{displayName}</bdi>
    </span>
}
