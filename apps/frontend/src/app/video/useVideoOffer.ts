import {useEffect, useMemo, useState} from "react"
import {RecentHistorySource} from "../../backends/recentHistory.ts"
import {dayOf} from "../../domain/video/dots.ts"
import {LOSS_MOMENT_SHARE, movedShare, storyOf, VideoStory} from "../../domain/video/story.ts"
import {encoderConfig} from "../../video/job.ts"
import {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {useAnnouncements} from "../announcements/announcementsStore.ts"
import {readHistory, useVideo} from "./videoStore.ts"
import {marked} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"

// Long enough that the map's first reads and draws are done.
const IDLE_TIMEOUT_MS = 10_000

export type VideoOffer = {
    // The tile and the moments' buttons are there.
    offered: boolean
    dot: boolean
    story?: VideoStory
}

export type VideoOfferProps = {
    source: RecentHistorySource
    ready: boolean
    flag: string
    // No arena plays, whose map is not the world's the 24 hours are of.
    allowed: boolean
    listenForClicks: ListenForClicks
}

let encodes: Promise<boolean> | undefined

export function videoEncodes(): Promise<boolean> {
    encodes ??= encoderConfig().then((config) => config !== undefined, () => false)
    return encodes
}

function whenIdle(run: () => void): () => void {
    if (typeof window.requestIdleCallback === "function") {
        const id = window.requestIdleCallback(run, {timeout: IDLE_TIMEOUT_MS})
        return () => window.cancelIdleCallback(id)
    }
    const id = window.setTimeout(run, IDLE_TIMEOUT_MS / 3)
    return () => window.clearTimeout(id)
}

// Who clicked today can make a video of its flag's day, where the browser encodes H.264 and no arena plays. The 24 hours
// are read once the map is up and the page idle, never on a render.
export function useVideoOffer({source, ready, flag, allowed, listenForClicks}: VideoOfferProps): VideoOffer {
    const [encoding, setEncoding] = useState(false)
    useEffect(() => {
        let live = true
        void videoEncodes().then((yes) => {
            if (live) setEncoding(yes)
        })
        return () => {
            live = false
        }
    }, [])

    const clickedOn = useVideo((video) => video.clickedOn)
    useEffect(() => listenForClicks(() => clickedOn(dayOf(Date.now()))), [listenForClicks, clickedOn])
    const clicked = useVideo((video) => video.clicked)
    const eligible = encoding && allowed && clicked === dayOf(Date.now())

    const read = useVideo((video) => video.read)
    useEffect(() => {
        if (!ready || !eligible || useVideo.getState().read !== undefined) return
        return whenIdle(() => void readHistory(source).catch((e) => console.error("could not read the map's last 24 hours", e)))
    }, [ready, eligible, source])

    const offered = eligible && read !== undefined
    const story = useMemo(() => read && storyOf(read.history, read.ground, flag), [read, flag])

    const light = useVideo((video) => video.light)
    useEffect(() => {
        if (story) light("visit", dayOf(Date.now()), movedShare(story))
    }, [story, light])

    // The day's loss is told once per account: not before its marks are known.
    const announce = useAnnouncements((announcements) => announcements.announce)
    const known = useGuides((guides) => guides.known)
    useEffect(() => {
        if (!known || !offered || !story || story.kind !== "loss" || movedShare(story) < LOSS_MOMENT_SHARE) return
        const today = dayOf(Date.now())
        const {marks, mark} = useGuides.getState()
        if (marked(marks, "videoLoss", today)) return
        mark("videoLoss", today)
        announce({kind: "video", story})
    }, [known, offered, story, announce])

    const dot = useVideo((video) => video.dots.on)
    return {offered, dot: offered && dot, story}
}
