import {ReactNode, useEffect} from "react";
import {BombAnnouncement, ChampionAnnouncement, ChatAnnouncement, ChatMessage, FlagMissionAnnouncement,
    FortifyAnnouncement, KnockOutAnnouncement, RallyAnnouncement, MuteAnnouncement, MuteKind, Reaction, RoundAnnouncement,
    TsunamiAnnouncement, WorldGrewAnnouncement, MoveAnnouncement, ClashOpenedAnnouncement, ClashEndedAnnouncement} from "../../backends/chat.ts";
import SharedChatLog, {ChatLogWords} from "@clickplanet/ui/chat/ChatLog.tsx";
import AdminCrown from "../components/AdminCrown.tsx";
import CountryFlag from "../components/CountryFlag.tsx";
import Streak from "../badges/Streak.tsx";
import WornTitle from "../badges/WornTitle.tsx";
import SocialName from "../cosmetics/social/SocialName.tsx";
import {muteLengthOf, MuteUnit} from "../../domain/mute.ts";
import {medalOf} from "../../domain/roundReveal.ts";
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
import {emoteOf} from "./emotes.ts";
import {ChatEmote} from "./Emotes.tsx";
import {regionName, useClashDoor} from "../clashes/clashDoor.ts";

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
// announcements, the player's card and the reports this page made.
export default function ChatLog({onReact, ...props}: ChatLogProps) {
    const reported = useChat((chat) => chat.reported)
    const openPlayer = usePlayerCard((card) => card.open)
    const nameplates = useNameplates((store) => store.nameplates)
    const plateOf = (accountId: string) => accountId === "" ? null : nameplates[accountId]

    // Every render asks: a fresh nameplate costs nothing, and one gone stale is read again as the name shows it.
    useEffect(() => {
        const {ask} = useNameplates.getState()
        for (const message of props.messages) {
            ask(message.authorAccountId)
            if (message.replyTo) ask(message.replyTo.authorAccountId)
        }
    })

    return <SharedChatLog {...props}
                          words={wordsOfLog()}
                          reported={reported}
                          author={(accountId) => authorOf(plateOf(accountId))}
                          renderAuthor={({authorAccountId}, name) => plateOf(authorAccountId)?.guest
                              ? name : <SocialName accountId={authorAccountId} name={name}/>}
                          renderText={message => {
                              const emote = emoteOf(message, plateOf(message.authorAccountId))
                              if (emote) return <ChatEmote accountId={message.authorAccountId} emote={emote}/>
                          }}
                          onOpenAuthor={(message) => {
                              const author = lineOf(message.authorAccountId, message.countryCode, plateOf(message.authorAccountId))
                              if (author) openPlayer(author)
                          }}
                          lead={(message) => <span className="chat-message-country"
                                                   role="img"
                                                   aria-label={countryName(message.countryCode)}
                                                   title={countryName(message.countryCode)}>
                              <CountryFlag code={message.countryCode}/>
                          </span>}
                          badges={(message) => <>
                              {plateOf(message.authorAccountId)?.admin && <AdminCrown size={13}/>}
                              <WornTitle accountId={message.authorAccountId}/>
                              <Streak accountId={message.authorAccountId}/>
                          </>}
                          actions={(message, picking) => onReact && !message.removed &&
                              <AddReactionButton messageId={message.id} picking={picking.open} setPicking={picking.set}/>}
                          under={(message, picking) =>
                              <ReactionBar messageId={message.id}
                                           reactions={message.reactions}
                                           onReact={onReact && !message.removed
                                               ? (reaction, on) => onReact(message.id, reaction, on)
                                               : undefined}
                                           picking={picking.open}
                                           setPicking={picking.set}/>}
                          announcement={(announcement) => <AnnouncementLine announcement={announcement}/>}/>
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

function AnnouncementLine({announcement}: {announcement: ChatAnnouncement}) {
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
    }
}

// Where the clashes play, a tap on the line opens its clash.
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
        <span className="chat-announcement-icon" aria-hidden="true">🚚</span>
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
        <span className="chat-announcement-icon" aria-hidden="true">🌍</span>
        <span className="chat-announcement-text">{t("announcement.worldGrew", {times: announcement.times})}</span>
        <AnnouncedAt at={announcement.announcedAt}/>
    </li>
}

function RallyLine({announcement}: {announcement: RallyAnnouncement}) {
    const player = <strong>{announcement.name}</strong>

    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true">📣</span>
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
        <span className="chat-announcement-icon" aria-hidden="true">👑</span>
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
        <span className="chat-announcement-icon" aria-hidden="true">🎯</span>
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
        <span className="chat-announcement-icon" aria-hidden="true">🏆</span>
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
        <span className="chat-announcement-icon" aria-hidden="true">🛡️</span>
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
            <span className="chat-announcement-icon" aria-hidden="true">{announcement.own ? "⚔️" : "🏁"}</span>
            <strong>{roundOverOf(announcement)}</strong>
            {announcement.own && announcement.times > 1 && <span className="chat-round-times">×{translator().number(announcement.times)}</span>}
            <AnnouncedAt at={announcement.announcedAt}/>
        </span>
        {announcement.podium.length > 0 && <ol className="chat-round-podium">
            {announcement.podium.map((place) => <li key={place.country} className="chat-round-place">
                <span aria-hidden="true">{medalOf(place.rank)}</span>
                <CountryFlag code={place.country}/>
                <span className="chat-round-country">{countryName(place.country)}</span>
                <span className="chat-round-points">{translator().number(place.points, {signDisplay: "always"})}</span>
            </li>)}
        </ol>}
    </li>
}

function MuteLine({announcement}: {announcement: MuteAnnouncement}) {
    const length = muteLengthOf(announcement.seconds)

    return <li className="chat-announcement" data-at={announcement.announcedAt}>
        <span className="chat-announcement-icon" aria-hidden="true">🔇</span>
        <span className="chat-announcement-text">
            {rich(MUTE_LINES[announcement.muteKind][length.unit], {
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
            {announcement.tile === undefined ? "🌊" : "💥"}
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
        <span className="chat-announcement-icon" aria-hidden="true">🌊</span>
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
