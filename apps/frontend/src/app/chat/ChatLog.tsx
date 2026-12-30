import {memo, ReactNode, useCallback, useEffect, useMemo} from "react";
import {useShallow} from "zustand/react/shallow";
import {BombAnnouncement, ChampionAnnouncement, ChatAnnouncement, ChatMessage, ClashFactAnnouncement, FlagMissionAnnouncement,
    FortifyAnnouncement, KnockOutAnnouncement, RallyAnnouncement, MuteAnnouncement, MuteKind, Reaction, RoundAnnouncement,
    TsunamiAnnouncement, WorldGrewAnnouncement, MoveAnnouncement, ClashOpenedAnnouncement, ClashEndedAnnouncement} from "../../backends/chat.ts";
import SharedChatLog, {ChatLogWords, LinePicking} from "@clickplanet/ui/chat/ChatLog.tsx";
import AdminCrown from "../components/AdminCrown.tsx";
import CountryFlag from "../components/CountryFlag.tsx";
import Streak from "../badges/Streak.tsx";
import WornTitle from "../badges/WornTitle.tsx";
import {useBadges} from "../badges/badgesStore.ts";
import {useWorn} from "../cosmetics/wornStore.ts";
import {useFlags} from "../flags/flagsStore.ts";
import {useNamed} from "../../i18n/named.ts";
import SocialName from "../cosmetics/social/SocialName.tsx";
import {muteLengthOf, MuteUnit, PERMANENT_SECONDS} from "../../domain/mute.ts";
import {authorOf} from "./chatAuthor.ts";
import {lineOf} from "../nameplates/nameplate.ts";
import {useNameplates} from "../nameplates/nameplatesStore.ts";
import {QUOTE_LEADS} from "./quoteLeads.ts";
import ReactionBar, {AddReactionButton} from "./ReactionBar.tsx";
import {usePlayerCard} from "../players/playerCardStore.ts";
import {useChat} from "./chatStore.ts";
import {partsOf} from "../missions/orderParts.tsx";
import {t, translator} from "../../i18n/page.ts";
import {rich} from "../../i18n/rich.tsx";
import {Key} from "../../i18n/translator.ts";
import {groundsNamed} from "../news/groundsNamed.ts";
import {Emote, emoteIn} from "./emotes.ts";
import {ChatEmote} from "./Emotes.tsx";
import {regionName, useClashDoor} from "../clashes/clashDoor.ts";
import BonusIcon from "@clickplanet/ui/BonusIcon.tsx";
import RankCoin from "@clickplanet/ui/RankCoin.tsx";
import {MutedIcon, WaveIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
;
import "./ChatLog.css";

export type ChatLogProps = {
    messages: ChatMessage[]
    announcements?: ChatAnnouncement[]
    loading: boolean
    flashing?: ReadonlySet<string>
    onReact?: (messageId: string, reaction: Reaction, on: boolean) => void
    onReply?: (message: ChatMessage) => void
    onReport?: (message: ChatMessage) => void
    own?: (message: ChatMessage) => boolean
    seenUntil?: number
    onSeen?: (at: number) => void
    watching?: boolean
}

const CLOCK: Intl.DateTimeFormatOptions = {hour: "2-digit", minute: "2-digit"}

const MUTE_LINES: Record<MuteKind, Record<MuteUnit, Key>> = {
    chat: {
        week: "mute.chat.week",
        day: "mute.chat.day",
        hour: "mute.chat.hour",
        minute: "mute.chat.minute",
        second: "mute.chat.second",
    },
    gifs: {
        week: "mute.gifs.week",
        day: "mute.gifs.day",
        hour: "mute.gifs.hour",
        minute: "mute.gifs.minute",
        second: "mute.gifs.second",
    },
}

// The shared log, with what only this game has: the nameplates, the flags, the titles, the reactions, the
// announcements, the player's card and the reports this page made. Its render props stay the same and each line reads its
// own author's nameplate, so a line draws again only when it changes (see docs/chat.md).
function ChatLog({onReact, ...props}: ChatLogProps) {
    const reported = useChat((chat) => chat.reported)
    const openPlayer = usePlayerCard((card) => card.open)
    const {own} = props
    const {authors, accounts} = useMemo(() => accountsIn(props.messages), [props.messages])
    // Only the log's authors: a name read for a tag on the globe draws nothing here.
    const plates = useNameplates(useShallow((store) => accounts.map((accountId) => store.nameplates[accountId])))
    const author = useMemo(() => {
        const plateOf = new Map(accounts.map((accountId, index) => [accountId, plates[index]]))
        return (accountId: string) => authorOf(accountId === "" ? null : plateOf.get(accountId))
    }, [accounts, plates])
    const words = useMemo(wordsOfLog, [])

    // A line asked for its author's name, badges and looks each time it drew, and it now draws only when it changes: the
    // log asks for them as it opens and as each message lands. A fresh one costs nothing, a stale one is read again.
    useEffect(() => {
        const nameplates = useNameplates.getState()
        const badges = useBadges.getState()
        const worn = useWorn.getState()
        for (const accountId of accounts) nameplates.ask(accountId)
        for (const accountId of authors) {
            badges.ask(accountId)
            // As a line shows looks: only on an account's name, not on a guest's or on one gone or not read yet.
            if (nameplates.nameplates[accountId]?.guest === false) worn.ask(accountId)
        }
    }, [authors, accounts])

    const onOpenAuthor = useCallback((message: ChatMessage) => {
        const {authorAccountId, countryCode} = message
        const author = lineOf(authorAccountId, countryCode, authorAccountId === "" ? null : useNameplates.getState().nameplates[authorAccountId])
        if (author) openPlayer(author, "profile", own?.(message))
    }, [openPlayer, own])

    const actions = useCallback((message: ChatMessage, picking: LinePicking) => onReact && !message.removed &&
        <AddReactionButton messageId={message.id} picking={picking.open} setPicking={picking.set}/>, [onReact])

    const under = useCallback((message: ChatMessage, picking: LinePicking) =>
        <ReactionBar messageId={message.id}
                     reactions={message.reactions}
                     onReact={onReact && !message.removed
                         ? (reaction, on) => onReact(message.id, reaction, on)
                         : undefined}
                     picking={picking.open}
                     setPicking={picking.set}/>, [onReact])

    return <SharedChatLog {...props}
                          words={words}
                          reported={reported}
                          author={author}
                          renderAuthor={renderAuthor}
                          renderText={renderText}
                          onOpenAuthor={onOpenAuthor}
                          lead={lead}
                          badges={badges}
                          actions={actions}
                          under={under}
                          announcement={announcement}/>
}

export default memo(ChatLog)

// The accounts that wrote the log's lines, and those with the accounts its quotes name.
function accountsIn(messages: readonly ChatMessage[]): {authors: string[], accounts: string[]} {
    const authors = new Set<string>()
    const quoted = new Set<string>()
    for (const message of messages) {
        authors.add(message.authorAccountId)
        if (message.replyTo) quoted.add(message.replyTo.authorAccountId)
    }
    authors.delete("")
    quoted.delete("")
    return {authors: [...authors], accounts: [...new Set([...authors, ...quoted])]}
}

function lead(message: ChatMessage) {
    return <MessageCountry code={message.countryCode}/>
}

function renderAuthor({authorAccountId}: ChatMessage, name: string) {
    return <AuthorName accountId={authorAccountId} name={name}/>
}

function renderText(message: ChatMessage) {
    const emote = emoteIn(message)
    if (emote) return message.emote ? <ChatEmote emote={emote}/>
        : <EmoteText accountId={message.authorAccountId} emote={emote}/>
}

function badges({authorAccountId}: ChatMessage) {
    return <AuthorBadges accountId={authorAccountId}/>
}

function announcement(announcement: ChatAnnouncement) {
    return <AnnouncementLine announcement={announcement}/>
}

// What a line names may come after it draws: the board's places, and a flag opened or renamed since the build.
function useLateNames(): void {
    useNamed()
    useFlags((store) => store.catalog)
}

function MessageCountry({code}: {code: string}) {
    useLateNames()
    const name = countryName(code)
    return <span className="chat-message-country" role="img" aria-label={name} title={name}>
        <CountryFlag code={code}/>
    </span>
}

// A guest's name stays plain text.
function AuthorName({accountId, name}: {accountId: string, name: string}) {
    const guest = useNameplates((store) => store.nameplates[accountId]?.guest)
    return guest ? name : <SocialName accountId={accountId} name={name}/>
}

function AuthorBadges({accountId}: {accountId: string}) {
    const admin = useNameplates((store) => store.nameplates[accountId]?.admin === true)
    return <>
        {admin && <AdminCrown/>}
        <WornTitle accountId={accountId}/>
        <Streak accountId={accountId}/>
    </>
}

// Before chat recorded emote sends, only a known player's exact line could stand for an emote.
function EmoteText({accountId, emote}: {accountId: string, emote: Emote}) {
    const guest = useNameplates((store) => store.nameplates[accountId]?.guest)
    return guest === false ? <ChatEmote emote={emote}/> : emote.text
}

function wordsOfLog(): ChatLogWords {
    return {
        loading: t("chat.loading"),
        empty: t("chat.empty"),
        unread: t("chat.unread"),
        newMessages: t("chat.seeNewMessages"),
        removed: t("chat.removed"),
        gif: t("chat.gif"),
        reply: t("chat.reply"),
        replyTo: (player) => t("chat.replyTo", {player}),
        report: t("chat.report"),
        reported: t("chat.reported"),
        reportFrom: (player) => t("chat.reportMessageFrom", {player}),
        clock: clockOf,
        quote: (lead, parts) => rich(QUOTE_LEADS[lead], parts),
        locale: translator().locale,
    }
}

const AnnouncementLine = memo(function AnnouncementLine({announcement}: {announcement: ChatAnnouncement}) {
    useLateNames()
    switch (announcement.kind) {
        case "bomb":
            return <BombLine announcement={announcement}/>
        case "fortify":
            return <FortifyLine announcement={announcement}/>
        case "mute":
            return <MuteLine announcement={announcement}/>
        case "round":
            return <RoundLine announcement={announcement}/>
        case "champion":
            return <ChampionLine announcement={announcement}/>
        case "flag_mission":
            return <FlagMissionLine announcement={announcement}/>
        case "knock_out":
            return <KnockOutLine announcement={announcement}/>
        case "rally":
            return <RallyLine announcement={announcement}/>
        case "board_switched":
            return <WorldGrewLine announcement={announcement}/>
        case "tsunami":
            return <TsunamiLine announcement={announcement}/>
        case "move":
            return <MoveLine announcement={announcement}/>
        case "clash_opened":
            return <ClashOpenedLine announcement={announcement}/>
        case "clash_ended":
            return <ClashEndedLine announcement={announcement}/>
        case "clash_fact":
            return <ClashFactLine announcement={announcement}/>
    }
})

function ClashFactLine({announcement}: {announcement: ClashFactAnnouncement}) {
    const player = "name" in announcement ? <strong>{announcement.name}</strong> : undefined
    const flag = announcement.fact === "joined" || announcement.fact === "won" ? announcement.country : undefined
    const text = (() => {
        switch (announcement.fact) {
            case "joined":
                return rich("announcement.clashJoined", {player, country: <strong>{countryName(announcement.country)}</strong>})
            case "left":
                return rich(announcement.reason === "allegiance_changed" ? "announcement.clashLeftFlag" : "announcement.clashLeft", {player})
            case "kicked":
                return rich("announcement.clashKicked", {player})
            case "bet":
                return rich("announcement.clashBet", {player, from: translator().number(announcement.from), count: announcement.to})
            case "rules":
                return rich("announcement.clashRules", {
                    fromGame: <strong><bdi>{t(`clashes.game.${announcement.fromGame}`)}</bdi></strong>, fromTeam: announcement.fromTeam,
                    toGame: <strong><bdi>{t(`clashes.game.${announcement.toGame}`)}</bdi></strong>, toTeam: announcement.toTeam,
                })
            case "locked":
                return t("announcement.clashLocked")
            case "won":
                return rich("announcement.clashWon", {country: <strong>{countryName(announcement.country)}</strong>})
            case "cancelled":
                return t("announcement.clashCancelled")
        }
    })()

    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true">⚔️</span>
        {flag && <CountryFlag code={flag}/>}
        <span className="chat-announcement-text">{text}</span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function ClashOpenedLine({announcement}: {announcement: ClashOpenedAnnouncement}) {
    const on = useClashDoor((door) => door.on)
    const ground = useClashDoor((door) => door.ground)
    const region = regionName(ground(), announcement.board, announcement.province)
    const player = <strong>{announcement.name}</strong>
    const text = region === undefined
        ? rich("announcement.clashOpenedSomewhere", {player, count: announcement.count})
        : rich("announcement.clashOpened", {player, region: <strong>{region}</strong>, count: announcement.count})

    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true">⚔️</span>
        <CountryFlag code={announcement.country}/>
        {on
            ? <button type="button" className="chat-announcement-text chat-announcement-door"
                      onClick={() => useClashDoor.getState().show(announcement.clashId)}>{text}</button>
            : <span className="chat-announcement-text">{text}</span>}
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function ClashEndedLine({announcement}: {announcement: ClashEndedAnnouncement}) {
    const ground = useClashDoor((door) => door.ground)
    const region = regionName(ground(), announcement.board, announcement.province)
    const country = <strong>{countryName(announcement.winner)}</strong>

    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true">⚔️</span>
        <CountryFlag code={announcement.winner}/>
        <span className="chat-announcement-text">
            {region === undefined
                ? rich("announcement.clashEndedSomewhere", {country, count: announcement.tiles})
                : rich("announcement.clashEnded", {country, region: <strong>{region}</strong>, count: announcement.tiles})}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function MoveLine({announcement}: {announcement: MoveAnnouncement}) {
    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><Art name="truck"/></span>
        <CountryFlag code={announcement.country}/>
        <span className="chat-announcement-text">
            {rich("announcement.moved", {
                player: <strong>{announcement.name}</strong>,
                tiles: announcement.tiles,
                country: <strong>{countryName(announcement.country)}</strong>,
            })}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function WorldGrewLine({announcement}: {announcement: WorldGrewAnnouncement}) {
    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><img src="/static/logo-planet.svg" alt="" draggable={false}/></span>
        <span className="chat-announcement-text">{t("announcement.worldGrew", {times: announcement.times})}</span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function RallyLine({announcement}: {announcement: RallyAnnouncement}) {
    const player = <strong>{announcement.name}</strong>

    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><BonusIcon kind="rally"/></span>
        <CountryFlag code={announcement.country}/>
        <span className="chat-announcement-text">
            {announcement.landmass === undefined
                ? rich("announcement.rally", {player})
                : rich("announcement.rallyOn", {player, landmass: translator().landmass(announcement.landmass, announcement.ground)})}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function KnockOutLine({announcement}: {announcement: KnockOutAnnouncement}) {
    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><Art name="crown"/></span>
        <CountryFlag code={announcement.by}/>
        <span className="chat-announcement-text">
            {rich("announcement.knockedOut", {
                winner: <strong>{countryName(announcement.by)}</strong>,
                loser: <strong>{countryName(announcement.country)}</strong>,
            })}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

// The words of the moment the flag's own players see.
function FlagMissionLine({announcement}: {announcement: FlagMissionAnnouncement}) {
    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><Art name="target"/></span>
        <CountryFlag code={announcement.country}/>
        <span className="chat-announcement-text">
            {announcement.order
                ? rich("announcement.flagMissionOrder", {
                    country: <strong>{countryName(announcement.country)}</strong>,
                    order: partsOf(announcement.order).line,
                    points: announcement.points,
                })
                : rich("announcement.flagMission", {
                    country: <strong>{countryName(announcement.country)}</strong>,
                    points: announcement.points,
                })}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function ChampionLine({announcement}: {announcement: ChampionAnnouncement}) {
    return <li className="chat-announcement chat-announcement-champion" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><Art name="trophy"/></span>
        {announcement.countries.map((code) => <CountryFlag key={code} code={code}/>)}
        <strong className="chat-announcement-text">
            {t("announcement.champion", {
                countries: translator().list(announcement.countries.map(countryName)),
                count: announcement.countries.length,
                season: announcement.season,
            })}
        </strong>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function FortifyLine({announcement}: {announcement: FortifyAnnouncement}) {
    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><BonusIcon kind="shields"/></span>
        <CountryFlag code={announcement.country}/>
        <span className="chat-announcement-text">{fortifiedOf(announcement)}</span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

// "France fortified Bavaria, Germany". A province that reads as its country (a country's whole main landmass), and a
// landmass fortified before provinces, need no country after it.
function fortifiedOf({country, ground, landmass, province}: FortifyAnnouncement) {
    const flag = <strong>{countryName(country)}</strong>
    if (province === undefined) return rich("announcement.fortified", {country: flag, landmass: translator().landmass(landmass, ground)})
    const name = translator().province(province, landmass, ground)
    if (ground === "" || name === countryName(ground)) return rich("announcement.fortified", {country: flag, landmass: name})
    return rich("announcement.fortifiedProvince", {country: flag, province: name, ground: countryName(ground)})
}

function RoundLine({announcement}: {announcement: RoundAnnouncement}) {
    return <li className="chat-announcement chat-announcement-round" data-at={announcement.announcedAt}>
        <span className="chat-round-head">
            <span className="chat-announcement-icon" aria-hidden="true">{announcement.own ? <Art name="swords"/> : <Art name="finish"/>}</span>
            <strong>{roundOverOf(announcement)}</strong>
            {announcement.own && announcement.times > 1 && <span className="chat-round-times">×{translator().number(announcement.times)}</span>}
            <AnnouncedAt at={announcement.announcedAt}/>
        </span>
        {announcement.podium.length > 0 && <ol className="chat-round-podium">
            {announcement.podium.map((place) => <li key={place.country} className="chat-round-place">
                <RankCoin rank={place.rank} you={false}/>
                <CountryFlag code={place.country}/>
                <span className="chat-round-country">{countryName(place.country)}</span>
                <span className="chat-round-points">{translator().number(place.points, {signDisplay: "always"})}</span>
            </li>)}
        </ol>}
    </li>
}

function MuteLine({announcement}: {announcement: MuteAnnouncement}) {
    const length = muteLengthOf(announcement.seconds)
    const key = announcement.seconds === PERMANENT_SECONDS
        ? `mute.${announcement.muteKind}.permanent` as const
        : MUTE_LINES[announcement.muteKind][length.unit]

    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><MutedIcon/></span>
        <span className="chat-announcement-text">
            {rich(key, {
                player: <strong>{announcement.name}</strong>,
                count: length.count,
            })}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function BombLine({announcement}: {announcement: BombAnnouncement}) {
    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true">
            {announcement.tile === undefined ? <WaveIcon/> : <BonusIcon kind="bomb"/>}
        </span>
        <CountryFlag code={announcement.country}/>
        <span className="chat-announcement-text">
            {bombLineOf(announcement, <strong>{countryName(announcement.country)}</strong>)}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function TsunamiLine({announcement}: {announcement: TsunamiAnnouncement}) {
    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true"><WaveIcon/></span>
        <CountryFlag code={announcement.country}/>
        <span className="chat-announcement-text">
            {rich("announcement.bombedWave", {
                country: <strong>{countryName(announcement.country)}</strong>,
                grounds: groundsNamed(announcement.grounds),
            })}
        </span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function bombLineOf(announcement: BombAnnouncement, country: ReactNode): ReactNode {
    if (announcement.fish !== undefined && announcement.name !== undefined) {
        const fish = translator().number(announcement.fish, {notation: "compact", compactDisplay: "long"})
        return rich("announcement.oceanFriedFish", {player: <strong>{announcement.name}</strong>, fish})
    }
    if (announcement.grounds?.length) return rich("announcement.bombedWave", {country, grounds: groundsNamed(announcement.grounds)})
    if (announcement.tile === undefined) return rich("announcement.bombedOcean", {country})
    const landmass = announcement.ground === undefined ? "" : translator().landmass(announcement.landmass ?? 0, announcement.ground)
    if (landmass) return rich("announcement.bombedLand", {country, landmass})
    if (announcement.cleared === 0) return rich("announcement.bombedEmptyLand", {country})
    return rich("announcement.bombedTiles", {country, count: announcement.cleared})
}

function roundOverOf(round: RoundAnnouncement): string {
    if (!round.own) return t("announcement.dayOver", {day: round.number})
    return round.finale ? t("announcement.finalBattleOver") : t("announcement.battleOver")
}

function AnnouncedAt({at}: {at: number}) {
    return <time className="chat-announcement-time" dateTime={new Date(at).toISOString()}>
        {clockOf(at)}
    </time>
}

function clockOf(at: number): string {
    return translator().dateTime(at, CLOCK)
}

function countryName(code: string): string {
    return translator().country(code)
}
