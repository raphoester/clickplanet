import {useCallback, useState} from "react"
import {BackIcon} from "@clickplanet/ui/icons.tsx"
import type {ChatMessage, Gif, Reaction} from "../../backends/chat.ts"
import type {GifChoice, GifQuery} from "../../backends/gifs.ts"
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts"
import {t, translator} from "../../i18n/page.ts"
import ChatComposer from "../chat/ChatComposer.tsx"
import ChatLog from "../chat/ChatLog.tsx"
import {useChat} from "../chat/chatStore.ts"
import type {ChatRoomState} from "../chat/useChatRoom.ts"
import type {ClashChatRooms} from "./useClashChat.ts"
import {useChatIdentity} from "../chat/useChatIdentity.ts"
import {useNameplate} from "../nameplates/nameplatesStore.ts"
import ReportMessageModal from "../support/ReportMessageModal.tsx"
import "../chat/ChatPanel.css"
import "./ClashChat.css"

const UNREAD_CAP = 99

export function ClashChatButton({room, onOpen}: {room: ChatRoomState, onOpen: () => void}) {
    if (room.status === "unavailable") return null
    const unread = room.unread
    return <button type="button"
                   className="button button-secondary display clash-chat-open"
                   aria-label={unread > 0 ? t("clashes.chatUnread", {count: unread}) : t("clashes.chat")}
                   onClick={onOpen}>
        {t("clashes.chat")}
        {unread > 0 && <span className="chip chip-unread chip-display clash-chat-badge" key={unread} aria-hidden="true">
            {unread > UNREAD_CAP ? `${translator().number(UNREAD_CAP)}+` : translator().number(unread)}
        </span>}
    </button>
}

export type ClashChatProps = {
    room: ChatRoomState
    chat: ClashChatRooms
    // Seated now and the clash not over: the server has the last word (mayWrite, closed).
    seated: boolean
    over: boolean
    country: string
    accountId?: string
    onBack: () => void
}

export default function ClashChat({room, chat, seated, over, country, accountId, onBack}: ClashChatProps) {
    const [replyingTo, setReplyingTo] = useState<ChatMessage>()
    const [reporting, setReporting] = useState<ChatMessage>()
    const markReported = useChat((state) => state.markReported)
    const identity = useChatIdentity()
    const own = useNameplate(accountId ?? "")
    const visible = usePageVisible()
    const closed = over || room.closed
    const writes = room.mayWrite && seated && !closed

    const onReply = useCallback((message: ChatMessage) => setReplyingTo({...message}), [])
    const {react} = room
    const onReact = useCallback((messageId: string, reaction: Reaction, on: boolean) =>
        react({messageId, reaction, on}), [react])

    const send = async (text: string, gif?: Gif, emote?: true) => {
        const target = replyingTo
        setReplyingTo(undefined)
        const failed = await room.send({countryCode: country, text, replyTo: target?.id, gif, ...(emote && {emote})})
        if (failed !== undefined && failed !== "gone") setReplyingTo((current) => current ?? target)
        return failed === undefined
    }
    const {gifs} = chat
    const onSendGif = async (choice: GifChoice, query: GifQuery) => {
        const sent = await send("", choice.gif)
        if (sent) gifs?.markShared(choice, query)
        return sent
    }

    return <section className="clash-chat" aria-label={t("clashes.chatTitle")}>
        <header className="clash-chat-head">
            <button type="button" className="icon-button clash-chat-back" aria-label={t("common.back")} onClick={onBack}>
                <BackIcon/>
            </button>
            <h3 className="clash-chat-title display">{t("clashes.chatTitle")}</h3>
        </header>
        <div className="chat-body clash-chat-body">
            <ChatLog messages={room.messages}
                     announcements={room.announcements}
                     loading={room.status === "loading"}
                     seenUntil={room.seenUntil}
                     onSeen={room.onSeen}
                     watching={visible}
                     flashing={room.flashing}
                     onReact={writes ? onReact : undefined}
                     onReply={writes ? onReply : undefined}
                     onReport={setReporting}
                     own={room.own}/>
            {writes
                ? <ChatComposer accountId={accountId}
                                username={own && !own.guest ? own.name : undefined}
                                guestName={own?.guest ? own.name : undefined}
                                failure={room.failure}
                                mutedUntil={room.mutedUntil}
                                replyingTo={replyingTo}
                                onCancelReply={() => setReplyingTo(undefined)}
                                onSend={(text, emote) => send(text, undefined, emote)}
                                gifs={gifs && {search: gifs, locale: country, customer: identity.authorId}}
                                onSendGif={onSendGif}/>
                : closed && <p className="clash-chat-closed" role="status">{t("clashes.chatClosed")}</p>}
        </div>
        {reporting && <ReportMessageModal key={reporting.id}
                                          message={reporting}
                                          reporter={chat.reporter}
                                          onSent={markReported}
                                          onClose={() => setReporting(undefined)}/>}
    </section>
}
