import {memo, useEffect, useRef} from "react"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import {ShopIcon} from "@clickplanet/ui/icons.tsx"
import {useEscape} from "@clickplanet/ui/useEscape.ts"
import {t} from "../../i18n/page.ts"
import {EmoteArt} from "../cosmetics/art/index.ts"
import {nameOf} from "../cosmetics/collection/catalog.ts"
import {discover, useDiscoverable} from "../cosmetics/discover.ts"
import {useEmotePack} from "./emotePack.ts"
import type {Emote, Pack} from "./emotes.ts"
import "./Emotes.css"

// Incoming messages redraw the log. Reuse the SVG while still reading the author's current pack.
const Picture = memo(EmoteArt)

export function ChatEmote({accountId, emote}: {accountId: string, emote: Emote}) {
    const worn = useEmotePack(accountId)
    const matches = worn === emote.design
    const preview = useDiscoverable(matches ? emote.design : undefined)
    if (!matches) return emote.text

    const label = t(emote.label)
    const art = <Picture design={emote.design} reaction={emote.reaction}/>
    if (!preview) return <span role="img" aria-label={label} title={label}>{art}</span>

    const inspect = t("chat.emote.inspect", {emote: label, pack: nameOf(emote.design)})
    return <button type="button" className="chat-emote" aria-label={inspect} title={inspect}
                   onClick={() => discover(emote.design, "chat")}>
        {art}
    </button>
}

type PickerProps = {
    packs: Pack[]
    worn?: string
    onSend: (text: string) => void
    onClose: () => void
}

export function EmotePicker({packs, worn, onSend, onClose}: PickerProps) {
    const picker = useRef<HTMLDivElement>(null)
    useEscape(onClose)
    useEffect(() => {
        picker.current?.querySelector("button")?.focus({preventScroll: true})
    }, [])

    return <div ref={picker} className="panel-box chat-emote-picker" role="group" aria-label={t("collection.emotes")}>
        <ScrollArea className="chat-emote-packs">
            {packs.map(({id, emotes}) => {
                const pack = nameOf(id)
                if (id !== worn) return <button key={id} type="button" className="chat-emote-preview"
                                               aria-label={t("chat.emote.previewPack", {pack})}
                                               onClick={() => {
                                                   onClose()
                                                   discover(id, "chat")
                                               }}>
                    <span className="chat-emote-head">
                        <strong>{pack}</strong>
                        <span><ShopIcon size={14}/>{t("chat.emote.preview")}</span>
                    </span>
                    <span className="chat-emote-row">
                        {emotes.map(({reaction}) => <Picture key={reaction} design={id} reaction={reaction}/>)}
                    </span>
                </button>

                return <div key={id} role="group" aria-label={pack}>
                    <div className="chat-emote-head">
                        <strong>{pack}</strong>
                        <span>{t("chat.emote.hint")}</span>
                    </div>
                    <div className="chat-emote-row">
                        {emotes.map(({reaction, text, label}) => {
                            const send = t("chat.emote.send", {emote: t(label)})
                            return <button key={reaction} type="button" className="chat-emote-choice"
                                           aria-label={send} title={send} onClick={() => onSend(text)}>
                                <Picture design={id} reaction={reaction}/>
                            </button>
                        })}
                    </div>
                </div>
            })}
        </ScrollArea>
    </div>
}
