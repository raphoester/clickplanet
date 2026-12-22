import {useEffect} from "react"
import {ClipsBackend} from "../../backends/clips.ts"
import {announcementKeyOf} from "../../domain/announcements.ts"
import {nextBattleOf} from "../../domain/battle.ts"
import {revealFollowed} from "../../domain/roundReveal.ts"
import BattleDebrief from "../battle/BattleDebrief.tsx"
import BattleReveal from "../battle/BattleReveal.tsx"
import BattleTeaser from "../battle/BattleTeaser.tsx"
import {useSchedule} from "../battle/scheduleStore.ts"
import {useBattleReveal} from "../battle/useBattleReveal.ts"
import {useBattleTeaser} from "../battle/useBattleTeaser.ts"
import {useSeenBattle} from "../battle/useSeenBattle.ts"
import ClipNotice from "../clips/ClipNotice.tsx"
import {useClipNotice} from "../clips/useClipNotice.ts"
import FlagMissionDone from "../missions/FlagMissionDone.tsx"
import AskNudge from "../nudges/AskNudge.tsx"
import SaleNudge from "../nudges/SaleNudge.tsx"
import {useAsk} from "../nudges/useAsk.ts"
import {useNudgeLane} from "../nudges/useNudgeLane.ts"
import {useSaleNudge} from "../nudges/useSaleNudge.ts"
import RoundReveal from "../season/RoundReveal.tsx"
import {useRoundReveal} from "../season/useRoundReveal.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import TitleUnlocked from "../titles/TitleUnlocked.tsx"
import LevelUp from "../level/LevelUp.tsx"
import StreakMoment from "../streak/StreakMoment.tsx"
import {StreakAccount, useStreakMoment} from "../streak/useStreakMoment.ts"
import VideoMoment from "../video/VideoMoment.tsx"
import WorldGrew from "../world/WorldGrew.tsx"
import {useWorldGrew} from "../world/useWorldGrew.ts"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {wonTheDay} from "../../domain/roundReveal.ts"
import {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {useCountry} from "../countryStore.ts"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import {useShopSale} from "../shop/flagOffers.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {useAnnouncements} from "./announcementsStore.ts"
import {useMomentsAcrossTabs} from "./useMomentsAcrossTabs.ts"

export type MomentsProps = {
    shown: boolean
    // A first visit, which plays its clicks before a battle's teaser. Unknown until the account's takes are read: the
    // page then holds what a first visit holds back.
    guided: boolean | undefined
    listenForClicks: ListenForClicks
    clips: ClipsBackend
    clipsAccount?: string
    accountId?: string
    // A signed-in account, whose streak going up, kept by a freeze or broken plays its moment. None for a guest.
    streak?: StreakAccount
    play: PlaySound
    onWear: (id: string) => Promise<unknown>
    // Where the player can make a video: what a moment's button opens, and what lights the dots at a moment.
    video?: MomentVideo
    // The board the page draws: on the world's new board, "The world grew" once per browser.
    board: Promise<BoardAsset>
}

export type MomentVideo = {
    onMake: () => void
    onMoment: () => void
}

export default function Moments(props: MomentsProps) {
    const current = useAnnouncements((announcements) => announcements.queue[0])
    const announce = useAnnouncements((announcements) => announcements.announce)
    const dismiss = useAnnouncements((announcements) => announcements.dismiss)
    const busy = useAnnouncements((announcements) => announcements.holds.size > 0)
    const walletOpen = useWallet(state => !!state.dialog)
    useMomentsAcrossTabs()

    const countryCode = useCountry((store) => store.country.code)
    const battle = useSchedule((schedule) => schedule.battle)
    const closed = useSchedule((schedule) => schedule.closed)
    const battles = useSchedule((schedule) => schedule.battles)

    const now = Date.now()
    const seenBattle = useSeenBattle(battle)
    const reveal = useRoundReveal(closed, seenBattle)
    const battleReveal = useBattleReveal(battle, closed)
    const held = props.guided !== false
    const battleTeaser = useBattleTeaser(nextBattleOf(battles, now), now, held, props.listenForClicks)
    const clipNotice = useClipNotice(props.clips, props.clipsAccount)
    const worldGrew = useWorldGrew(props.board, props.guided)
    const streak = useStreakMoment(props.streak)
    const scene = {guided: held, battlePlays: battle !== undefined}
    const sale = useSaleNudge(scene, now)
    const saleRuns = useShopSale() !== undefined
    const asks = useAsk({...scene, saleRuns}, battleTeaser.teased, now)
    const laneOpen = useNudgeLane(props.shown)

    useEffect(() => {
        for (const due of reveal.due) announce(due)
    }, [announce, reveal.due])
    useEffect(() => {
        if (battleReveal.battle) announce({kind: "battle", battle: battleReveal.battle})
    }, [announce, battleReveal.battle])
    useEffect(() => {
        if (clipNotice.appearance) announce({kind: "clip", appearance: clipNotice.appearance})
    }, [announce, clipNotice.appearance])
    useEffect(() => {
        if (streak.moment) announce({kind: "streak", moment: streak.moment})
    }, [announce, streak.moment])
    useEffect(() => {
        if (worldGrew.grew) announce({kind: "worldGrew", grew: worldGrew.grew})
    }, [announce, worldGrew.grew])

    const nudgeDue = laneOpen && current === undefined && !busy
    useEffect(() => {
        if (!nudgeDue) return
        if (battleTeaser.teaser) announce({kind: "teaser", ...battleTeaser.teaser})
        else if (sale.due) announce({kind: "sale", sale: sale.due})
        else if (asks.ask) announce({kind: "ask", ask: asks.ask})
    }, [announce, nudgeDue, battleTeaser.teaser, sale.due, asks.ask])

    const video = props.video
    const videoMoment = props.shown && video !== undefined && current !== undefined && (current.kind === "clip" || current.kind === "video"
        || (current.kind === "round" && wonTheDay(current.closed, countryCode)))
    const onMoment = video?.onMoment
    useEffect(() => {
        if (videoMoment) onMoment?.()
    }, [videoMoment, onMoment])

    // A streak reveal must not take focus or play its celebration behind a payment receipt.
    if (!props.shown || !current || busy || (current.kind === "streak" && walletOpen)) return null

    const key = announcementKeyOf(current)
    switch (current.kind) {
        case "title":
            return <TitleUnlocked key={key}
                                  title={current.title}
                                  play={props.play}
                                  onWear={props.onWear}
                                  onClose={dismiss}/>
        case "level":
            return <LevelUp key={key} level={current.level} from={current.from} play={props.play} onClose={dismiss}/>
        case "streak":
            return <StreakMoment key={key}
                                 moment={current.moment}
                                 play={props.play}
                                 onClose={() => {
                                     streak.dismiss(current.moment)
                                     dismiss()
                                 }}/>
        case "round":
        case "results":
            return <RoundReveal key={key}
                                closed={current.closed}
                                results={current.kind === "results"}
                                countryCode={countryCode}
                                play={props.play}
                                onMakeVideo={current.kind === "round" && wonTheDay(current.closed, countryCode) ? video?.onMake : undefined}
                                onClose={() => {
                                    reveal.dismiss(current)
                                    dismiss()
                                }}/>
        case "over":
        case "points":
        case "players":
            return <BattleDebrief key={key}
                                  screen={current.kind}
                                  closed={current.closed}
                                  countryCode={countryCode}
                                  accountId={props.accountId}
                                  more={revealFollowed(current, seenBattle)}
                                  play={props.play}
                                  onClose={() => {
                                      reveal.dismiss(current)
                                      dismiss()
                                  }}/>
        case "battle":
            return <BattleReveal key={key}
                                 battle={current.battle}
                                 play={props.play}
                                 onClose={() => {
                                     battleReveal.dismiss()
                                     dismiss()
                                 }}/>
        case "teaser":
            return <BattleTeaser key={key}
                                 battle={current.battle}
                                 cards={current.cards}
                                 asked={current.asked}
                                 play={props.play}
                                 onClose={() => {
                                     battleTeaser.dismiss(current.battle)
                                     dismiss()
                                 }}/>
        case "clip":
            return <ClipNotice key={key}
                               appearance={current.appearance}
                               play={props.play}
                               onMakeVideo={video?.onMake}
                               onClose={() => {
                                   clipNotice.dismiss(current.appearance)
                                   dismiss()
                               }}/>
        case "video":
            return video === undefined ? null : <VideoMoment key={key}
                                                            story={current.story}
                                                            play={props.play}
                                                            onMake={video.onMake}
                                                            onClose={dismiss}/>
        case "flagMission":
            return <FlagMissionDone key={key}
                                    mission={current.mission}
                                    country={current.country}
                                    play={props.play}
                                    onClose={dismiss}/>
        case "worldGrew":
            return <WorldGrew key={key}
                              grew={current.grew}
                              play={props.play}
                              onClose={() => {
                                  worldGrew.dismiss()
                                  dismiss()
                              }}/>
        case "sale":
            return <SaleNudge key={key}
                              sale={current.sale}
                              onOpen={() => {
                                  sale.seen(current.sale)
                                  dismiss()
                                  if (useWallet.getState().mode === "shekels") useWallet.getState().open()
                                  else useShopPanel.getState().show("flagTime", "flag")
                              }}
                              onClose={() => {
                                  sale.seen(current.sale)
                                  dismiss()
                              }}/>
        case "ask":
            return <AskNudge key={key}
                             ask={current.ask}
                             onOpen={() => {
                                 asks.open(current.ask)
                                 dismiss()
                             }}
                             onClose={() => {
                                 asks.close(current.ask)
                                 dismiss()
                             }}/>
    }
}
