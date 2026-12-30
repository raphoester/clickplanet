import {PERMANENT_UNTIL} from "../../domain/mute.ts";
import {ChatMessage, MAX_TEXT_LENGTH} from "../../backends/chat.ts";
import {GifChoice, GifQuery} from "../../backends/gifs.ts";
import {quoteOf} from "../../domain/chatLog.ts";
import {paintOf} from "../nameplates/nameplate.ts";
import {useNameplate} from "../nameplates/nameplatesStore.ts";
import {describeEnd} from "../endTime.ts";
import {quoteStyle} from "./authorStyle.ts";
import GifPicker, {GifOffer} from "./GifPicker.tsx";
import QuoteLine from "./QuoteLine.tsx";
import SharedChatComposer from "@clickplanet/ui/chat/ChatComposer.tsx";
import {ChatSendFailure} from "./useRoomLog.ts";
import {t, translator} from "../../i18n/page.ts";
import {Key} from "../../i18n/translator.ts";
import {EmoteArt} from "../cosmetics/art/index.ts";
import {useDiscoverableItems} from "../cosmetics/discover.ts";
import {useShallow} from "zustand/react/shallow";
import {useCosmetics} from "../cosmetics/cosmeticsStore.ts";
import {emotePacks} from "./emotes.ts";
import {EmotePicker} from "./Emotes.tsx";

const packIds = emotePacks.map(pack => pack.id)

export type ChatComposerProps = {
    accountId?: string
    username?: string
    guestName?: string
    failure?: ChatSendFailure
    mutedUntil?: number
    replyingTo?: ChatMessage
    onCancelReply?: () => void
    onSend: (text: string, emote?: true) => Promise<boolean>
    gifs?: GifOffer
    onSendGif?: (choice: GifChoice, query: GifQuery) => Promise<boolean>
}

const FAILURES: Record<ChatSendFailure, Key> = {
    'rate-limited': "chat.failure.rateLimited",
    'blocked': "chat.failure.blocked",
    'muted': "chat.failure.muted",
    'gifs-muted': "chat.failure.gifsMuted",
    'rejected': "chat.failure.rejected",
    'gone': "chat.failure.gone",
    'no-session': "chat.failure.noSession",
    'failed': "chat.failure.failed",
}

// The shared composer, with what only this game has: the account's name, the mute, the reply's nameplate, the GIFs.
export default function ChatComposer(props: ChatComposerProps) {
    const {replyingTo, gifs} = props
    const painted = paintOf(useNameplate(replyingTo?.authorAccountId ?? ""))
    const owned = useCosmetics(useShallow(state => props.accountId && state.collection === "ready"
        ? state.owned.filter(item => item.slot === "emotes").map(item => item.itemId)
        : []))
    const previews = useDiscoverableItems(packIds)
    const packs = emotePacks.filter(pack => owned.includes(pack.id) || previews.includes(pack.id))
        .sort((a, b) => Number(owned.includes(b.id)) - Number(owned.includes(a.id)))

    return <SharedChatComposer
        maxLength={MAX_TEXT_LENGTH}
        words={{
            message: t("chat.composer.message"),
            placeholder: t(packs.length && gifs ? "chat.composer.message" : "chat.composer.placeholder"),
            send: t("common.send"),
            cancelReply: t("chat.composer.cancelReply"),
            gif: t("chat.gif"),
            gifs: t("chat.gifs"),
            left: (count) => translator().number(count),
        }}
        identity={props.username !== undefined
            ? {text: t("chat.composer.as", {player: props.username}), hint: t("chat.composer.renameHint")}
            : {
                text: props.guestName === undefined ? t("chat.composer.asGuest") : t("chat.composer.as", {player: props.guestName}),
                hint: t("chat.composer.pickNameHint"),
            }}
        notice={props.failure && noticeOf(props.failure, props.mutedUntil)}
        replying={replyingTo && {
            to: replyingTo,
            quote: <QuoteLine quote={quoteOf(replyingTo)} lead="replyingTo"/>,
            style: quoteStyle(painted),
            onCancel: () => props.onCancelReply?.(),
        }}
        onSend={props.onSend}
        emotes={packs.length ? {
            label: t("collection.emotes"),
            icon: <EmoteArt design={packs[0].id} reaction={0}/>,
            onSend: text => props.onSend(text, true),
            picker: (send, close) => <EmotePicker packs={packs} owned={owned} onSend={send} onClose={close}/>,
        } : undefined}
        gifPicker={gifs && ((close) =>
            <GifPicker offer={gifs}
                       onPick={(choice, query) => {
                           close()
                           void props.onSendGif?.(choice, query)
                       }}
                       onClose={close}/>)}/>
}

function noticeOf(failure: ChatSendFailure, mutedUntil: number | undefined): string {
    if (mutedUntil === undefined || mutedUntil === PERMANENT_UNTIL) return t(FAILURES[failure])

    const time = describeEnd(mutedUntil, Date.now())
    if (failure === 'muted') return t("chat.failure.mutedUntil", {time})
    if (failure === 'gifs-muted') return t("chat.failure.gifsMutedUntil", {time})
    return t(FAILURES[failure])
}
