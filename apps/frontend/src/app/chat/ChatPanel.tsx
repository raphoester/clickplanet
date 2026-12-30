import {ReactNode, useCallback, useEffect, useId, useLayoutEffect, useRef, useState} from "react";
import {ChatBackend, ChatMessage, Gif, OutgoingMessage, Reaction} from "../../backends/chat.ts";
import {GifChoice, GifQuery, GifSearch} from "../../backends/gifs.ts";
import {PlayerReporter} from "../../backends/support.ts";
import {Country} from "../../domain/countries.ts";
import {ChevronIcon} from "@clickplanet/ui/icons.tsx";
import CountryFlag from "../components/CountryFlag.tsx";
import {useSmallFrame} from "../compact.ts";
import {truncate} from "../truncate.ts";
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts";
import {PlaySound} from "../sound/soundPlayer.ts";
import Sheet from "../hud/Sheet.tsx";
import PlayersPanel from "../players/PlayersPanel.tsx";
import {onlineCount, useRoster} from "../players/rosterStore.ts";
import {authorStyle} from "./authorStyle.ts";
import {nameOf, paintOf} from "../nameplates/nameplate.ts";
import {useNameplate} from "../nameplates/nameplatesStore.ts";
import {RESIZE_EDGES} from "./chatSize.ts";
import ChatComposer from "./ChatComposer.tsx";
import ChatLog from "./ChatLog.tsx";
import {authorOf} from "./chatAuthor.ts";
import SharedChatToast from "@clickplanet/ui/chat/ChatToast.tsx";
import ReportMessageModal from "../support/ReportMessageModal.tsx";
import DiscordBar from "./DiscordBar.tsx";
import LockedRoom from "./LockedRoom.tsx";
import {newMessages} from "./newMessages.ts";
import {DiscordOffer} from "../alerts/useDiscordAlerts.ts";
import {ChatRoomState, useChatRoom} from "./useChatRoom.ts";
import {useChatIdentity} from "./useChatIdentity.ts";
import {useChatSize} from "./useChatSize.ts";
import {useChat} from "./chatStore.ts";
import {useScreen} from "../hud/screenStore.ts";
import {t, translator} from "../../i18n/page.ts";
import {wordsOf} from "./wordsOf.ts";
import "./ChatPanel.css"

export type FlagRoom = {
    country: Country
    backend: ChatBackend
}

export type LobbyRoom = {
    id: string
    backend: ChatBackend
    country: string
    name?: string
}

export type ChatPanelProps = {
    asleep?: boolean
    backend: ChatBackend
    flagRoom?: FlagRoom
    lobbyRoom?: LobbyRoom
    onLobbyChatOpened?: () => void
    lobbyChatHint?: ReactNode
    onLeftRoom?: () => void
    country: Country
    playSound?: PlaySound
    accountId?: string
    username?: string
    reporter: PlayerReporter
    compact?: boolean
    open?: boolean
    onOpenChange?: (open: boolean) => void
    discord?: DiscordOffer
    onSignIn?: () => void
    gifs?: GifSearch
}

type View = "world" | "flag" | "lobby" | "online"

const UNREAD_CAP = 99

const PEEK_AUTHOR_MAX_LENGTH = 12

export default function ChatPanel(props: ChatPanelProps) {
    const chosen = useScreen((screen) => screen.chatOpen)
    const setChosen = useScreen((screen) => screen.setChatOpen)
    const small = useSmallFrame()
    const isOpen = props.open ?? chosen ?? !small
    const {onOpenChange} = props
    const setOpen = useCallback((open: boolean) => onOpenChange ? onOpenChange(open) : setChosen(open), [onOpenChange, setChosen])
    const {lobbyRoom, onLobbyChatOpened} = props
    const openLobbyId = isOpen ? lobbyRoom?.id : undefined
    const [previousLobbyId, setPreviousLobbyId] = useState(openLobbyId)
    const [view, setView] = useState<View>(openLobbyId === undefined ? "world" : "lobby")
    const online = useRoster(onlineCount)
    const visible = usePageVisible() && !props.asleep
    const looking = isOpen && visible

    const [reply, setReply] = useState<{room: string, message: ChatMessage}>()
    const [reporting, setReporting] = useState<ChatMessage>()
    const setUnread = useChat((chat) => chat.setUnread)
    const markReported = useChat((chat) => chat.markReported)
    const bodyId = useId()
    const panel = useRef<HTMLElement>(null)
    const tabList = useRef<HTMLDivElement>(null)
    const {startResize, resetSize} = useChatSize(panel)

    if (previousLobbyId !== openLobbyId) {
        setPreviousLobbyId(openLobbyId)
        if (openLobbyId !== undefined) {
            setView("lobby")
            setReply(undefined)
        }
    }

    const {accountId, username, playSound, flagRoom, onSignIn} = props
    const locked = onSignIn !== undefined
    const lobby = useChatRoom({
        asleep: props.asleep,
        backend: lobbyRoom?.backend, accountId, playSound,
        seeing: looking && view === "lobby",
    })
    const inLobby = lobbyRoom !== undefined && lobby.status !== "unavailable"
    const world = useChatRoom({
        asleep: props.asleep,
        backend: props.backend, accountId, playSound,
        seeing: looking && (view === "world" || (view === "online" && online === undefined) || (view === "lobby" && !inLobby)),
    })
    const flag = useChatRoom({
        asleep: props.asleep,
        backend: flagRoom?.backend, accountId, playSound: locked ? undefined : playSound, onLeft: props.onLeftRoom,
        seeing: looking && view === "flag" && !locked,
    })
    const identity = useChatIdentity()
    // A guest learns its name from the first message it sends.
    const guestName = useNameplate(world.ownAccount ?? flag.ownAccount ?? "")?.name

    const flagOpen = flagRoom !== undefined && flag.status !== 'unavailable'
    const flagRead = flagOpen && !locked
    const flagCountry = locked ? flagRoom?.country ?? props.country : flagOpen ? flagRoom.country : undefined
    const shown: View = (view === "flag" && !flagCountry) || (view === "lobby" && !inLobby) ? "world" : view
    const readingLobby = shown === "lobby"
    const room: ChatRoomState = shown === "flag" ? flag : readingLobby ? lobby : world
    const roomKey = readingLobby ? `lobby-${lobbyRoom?.id}` : shown === "flag" ? `flag-${flagRoom?.country.code}` : "world"
    const activeRoom = useRef(roomKey)
    activeRoom.current = roomKey
    const replyingTo = reply?.room === roomKey ? reply.message : undefined

    useEffect(() => {
        if (view === "flag" && !flagCountry) setView("world")
        if (view === "lobby" && !lobbyRoom) setView("world")
    }, [view, flagCountry, lobbyRoom])

    useEffect(() => {
        if (isOpen && readingLobby) onLobbyChatOpened?.()
    }, [isOpen, readingLobby, onLobbyChatOpened])

    useLayoutEffect(() => {
        if (!isOpen || !inLobby || !tabList.current) return
        const list = tabList.current
        const reveal = () => {
            const tab = list.querySelector('[aria-selected="true"]')
            if (!tab) return
            const {left, right} = list.getBoundingClientRect()
            const selected = tab.getBoundingClientRect()
            if (selected.left < left) list.scrollLeft += selected.left - left
            else if (selected.right > right) list.scrollLeft += selected.right - right
        }
        reveal()
        if (typeof ResizeObserver === "undefined") return
        const resize = new ResizeObserver(reveal)
        resize.observe(list)
        return () => resize.disconnect()
    }, [isOpen, inLobby, shown, props.compact])

    const unread = world.unread + (flagRead ? flag.unread : 0) + (inLobby ? lobby.unread : 0)

    useEffect(() => {
        setUnread(unread)
    }, [unread, setUnread])

    // The tab's badge and the reports go with the panel.
    useEffect(() => () => useChat.setState(useChat.getInitialState(), true), [])

    // A copy each time: Reply pressed again on the same message puts the focus back in the box.
    const onReply = useCallback((message: ChatMessage) => setReply({room: roomKey, message: {...message}}), [roomKey])

    // The same function while the room is the same: a new one draws every line of the log again.
    const {react} = room
    const onReact = useCallback((messageId: string, reaction: Reaction, on: boolean) =>
        react({messageId, reaction, on}), [react])

    const {reporter} = props

    if (world.status === 'unavailable') return null

    const choose = (next: View) => {
        if (next !== shown) setReply(undefined)
        setView(next)
    }

    const countryCode = readingLobby && lobbyRoom ? lobbyRoom.country : props.country.code
    const writes = !readingLobby || (lobby.status === "ready" && lobby.mayWrite && !lobby.closed)
    const send = async (text: string, gif?: Gif, emote?: true) => {
        const target = replyingTo
        const message: OutgoingMessage = {
            countryCode,
            text,
            replyTo: target?.id,
            gif,
            ...(emote && {emote}),
        }

        setReply(undefined)
        const failed = await room.send(message)
        if (failed !== undefined && failed !== 'gone' && target && activeRoom.current === roomKey) {
            setReply(current => current ?? {room: roomKey, message: target})
        }
        return failed === undefined
    }

    const {gifs} = props
    const gifOffer = gifs && {search: gifs, locale: countryCode, customer: identity.authorId, onSignIn: readingLobby ? undefined : onSignIn}
    const onSendGif = async (choice: GifChoice, query: GifQuery) => {
        const sent = await send("", choice.gif)
        if (sent) gifs?.markShared(choice, query)
        return sent
    }

    const tabs = (online !== undefined || flagCountry || inLobby) &&
        <div ref={tabList} className={inLobby ? "segments chat-tabs chat-tabs--lobby" : "segments chat-tabs"}
             role="tablist" aria-label={t("chat.title")}>
        {inLobby && <RoomTab on={readingLobby} name={t("clashes.chatLobby")} unread={lobby.unread} onClick={() => choose("lobby")}/>}
        <RoomTab on={shown === "world"} name={flagCountry || inLobby ? t("chat.world") : t("chat.title")} unread={world.unread}
                 onClick={() => choose("world")}/>
        {flagCountry && <RoomTab on={shown === "flag"} name={translator().country(flagCountry.code)} flag={flagCountry.code}
                                 unread={flag.unread} locked={locked} onClick={() => choose("flag")}/>}
        {online !== undefined && <button type="button"
                                         role="tab"
                                         aria-selected={shown === "online"}
                                         aria-label={t("chat.playersOnline", {count: online})}
                                         className="segment chat-tab"
                                         onClick={() => choose("online")}>
            {t("chat.online", {count: online})}
        </button>}
    </div>

    const body: ReactNode = shown === "online" && online !== undefined
        ? <div className="chat-players"><PlayersPanel/></div>
        : shown === "flag" && flagCountry && onSignIn
        ? <LockedRoom country={flagCountry} unread={flag.unread} onSignIn={onSignIn}/>
        : <>
            {readingLobby
                ? lobbyRoom?.name && <h3 className="chat-lobby-name">{lobbyRoom.name}</h3>
                : <DiscordBar discord={props.discord} flagName={translator().country(props.country.code)}/>}

            <ChatLog key={roomKey}
                     messages={room.messages}
                     announcements={room.announcements}
                     loading={room.status === 'loading'}
                     seenUntil={room.seenUntil}
                     onSeen={room.onSeen}
                     watching={visible}
                     flashing={room.flashing}
                     onReact={writes ? onReact : undefined}
                     onReply={writes ? onReply : undefined}
                     onReport={setReporting}
                     own={room.own}/>

            {writes ? <ChatComposer key={readingLobby ? `composer-${roomKey}` : `public-${countryCode}`}
                                    accountId={locked && !readingLobby ? undefined : accountId}
                                    username={username}
                                    guestName={username === undefined ? guestName : undefined}
                                    failure={room.failure}
                                    mutedUntil={room.mutedUntil}
                                    replyingTo={replyingTo}
                                    onCancelReply={() => setReply(undefined)}
                                    onSend={(text, emote) => send(text, undefined, emote)}
                                    gifs={gifOffer}
                                    onSendGif={onSendGif}/>
                : lobby.closed && <p className="chat-lobby-closed" role="status">{t("clashes.chatClosed")}</p>}

            {reporting && <ReportMessageModal key={reporting.id}
                                              message={reporting}
                                              reporter={reporter}
                                              onSent={markReported}
                                              onClose={() => setReporting(undefined)}/>}
        </>

    const toast = newest(world.toast, flagRead ? flag.toast : undefined, inLobby ? lobby.toast : undefined)

    if (props.compact) {
        if (isOpen) {
            return <Sheet title={t("chat.liveChat")}
                          head={tabs ?? <span className="chat-sheet-title">{t("chat.title")}</span>}
                          className={readingLobby ? "chat-sheet chat-lobby" : "chat-sheet"}
                          onClose={() => setOpen(false)}>
                {body}
            </Sheet>
        }

        return toast ? <ChatToast key={toast.id} message={toast} onOpen={() => setOpen(true)}/> : null
    }

    const latest = newest(
        world.unread > 0 ? world.messages[world.messages.length - 1] : undefined,
        flagRead && flag.unread > 0 ? flag.messages[flag.messages.length - 1] : undefined,
        inLobby && lobby.unread > 0 ? lobby.messages[lobby.messages.length - 1] : undefined,
    )
    const waiting = !isOpen && unread > 0

    return <section ref={panel} className={panelClass(isOpen, waiting)} aria-label={t("chat.liveChat")}>
        {isOpen && RESIZE_EDGES.map(edge =>
            <div key={edge}
                 className={`chat-resize chat-resize-${edge}`}
                 aria-hidden="true"
                 title={t("chat.resize")}
                 onPointerDown={event => startResize(edge, event)}
                 onDoubleClick={resetSize}/>)}

        {inLobby && (!isOpen || !readingLobby) && props.lobbyChatHint}
        {isOpen
            ? <div className="chat-header chat-header-open">
                {tabs ?? <span className="chat-header-title">{t("chat.title")}</span>}
                <button type="button"
                        className="icon-button chat-fold"
                        aria-label={t("chat.fold")}
                        aria-expanded={true}
                        aria-controls={bodyId}
                        onClick={() => setOpen(false)}>
                    <ChevronIcon/>
                </button>
            </div>
            : <button type="button"
                      className="chat-header"
                      aria-expanded={false}
                      onClick={() => setOpen(true)}>
                <span className="chat-header-row">
                    <span className="chat-header-title">{t("chat.title")}</span>
                    {waiting &&
                        <span className="chip chip-unread chip-display chat-badge"
                              key={unread}
                              aria-label={newMessages(unread)}>
                            {badgeCount(unread)}
                        </span>}
                    <span className="chat-chevron">
                        <ChevronIcon/>
                    </span>
                </span>

                {waiting && latest && <ChatPeek key={latest.id} message={latest}/>}
            </button>}

        {isOpen && <div className={readingLobby ? "chat-body chat-lobby" : "chat-body"} id={bodyId}>{body}</div>}
    </section>
}

function ChatToast({message, onOpen}: {message: ChatMessage, onOpen: () => void}) {
    const author = authorOf(useNameplate(message.authorAccountId))

    return <SharedChatToast author={author}
                            text={wordsOf(message)}
                            label={t("chat.openWith", {player: author.name, message: wordsOf(message)})}
                            locale={translator().locale}
                            onOpen={onOpen}/>
}

function ChatPeek({message}: {message: ChatMessage}) {
    const nameplate = useNameplate(message.authorAccountId)

    return <span className="chat-peek" aria-hidden="true" style={authorStyle(paintOf(nameplate))}>
        <span className="chat-peek-author">{truncate(nameOf(nameplate), PEEK_AUTHOR_MAX_LENGTH)}</span>
        <span className="chat-peek-text">{wordsOf(message)}</span>
    </span>
}

type RoomTabProps = {
    on: boolean
    name: string
    flag?: string
    unread: number
    locked?: boolean
    onClick: () => void
}

function RoomTab({on, name, flag, unread, locked, onClick}: RoomTabProps) {
    const missed = (!on || locked === true) && unread > 0

    return <button type="button"
                   role="tab"
                   aria-selected={on}
                   aria-label={missed ? t("chat.roomUnread", {room: name, count: unread}) : name}
                   title={flag && name}
                   className={flag ? "segment chat-tab chat-tab--flag" : "segment chat-tab"}
                   onClick={onClick}>
        {flag ? <><CountryFlag code={flag}/><span className="chat-tab-name">{name}</span></> : name}
        {missed && <span className="chip chip-unread chip-display chat-badge" key={unread} aria-hidden="true">{badgeCount(unread)}</span>}
    </button>
}

function newest(...messages: (ChatMessage | undefined)[]): ChatMessage | undefined {
    return messages.reduce<ChatMessage | undefined>(
        (latest, message) => message && (!latest || message.sentAt > latest.sentAt) ? message : latest, undefined)
}

function badgeCount(unread: number): string {
    return unread > UNREAD_CAP ? `${translator().number(UNREAD_CAP)}+` : translator().number(unread)
}

function panelClass(isOpen: boolean, waiting: boolean): string {
    return ["chat", "panel", isOpen && "chat-open", waiting && "chat-waiting"].filter(Boolean).join(" ")
}
