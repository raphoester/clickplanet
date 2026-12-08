import {describe, expect, it} from "vitest"
import {PlayerTitle} from "../backends/progression.ts"
import {ClosedRound} from "../backends/standings.ts"
import {Announcement, announced, announcementKeyOf, closesInEveryTab, withdrawn} from "./announcements.ts"

const title = {id: "warlord", name: "Warlord"} as PlayerTitle
const battle = {entryId: "entry-1", since: 1, endsAt: 2, description: "", roundId: "entry-1"}
const closed = {moment: "day", season: 0, number: 5, endedAt: 3} as ClosedRound

const unlock: Announcement = {kind: "title", title}
const start: Announcement = {kind: "battle", battle}
const teaser: Announcement = {
    kind: "teaser",
    battle: {entryId: "", startsAt: 5, endsAt: 6, description: "", times: 3, endsSeason: true, roundId: "season-0/finale"},
    cards: [],
}
const clip: Announcement = {kind: "clip", appearance: {postId: "post-1", title: "FRANCE VS TURKEY", scheduledAt: 4, links: []}}
const flagMission: Announcement = {
    kind: "flagMission",
    mission: {id: "8b4a8dc8", order: {kind: "breakShields", country: "pw", goal: 450, reached: 450}, points: 2, done: true},
    country: "fr",
}
const round: Announcement = {kind: "round", closed}
const over: Announcement = {kind: "over", closed: {...closed, number: 1, moment: "battle", roundId: "entry-1"}}
const results: Announcement = {kind: "results", closed: {...closed, number: 1, moment: "battle", roundId: "entry-1"}}

describe("the announcements", () => {
    it("are keyed by what they announce", () => {
        expect(announcementKeyOf(unlock)).toBe("title:warlord")
        expect(announcementKeyOf({kind: "level", level: {level: 12, xp: 18_700, levelXp: 18_634, nextLevelXp: 24_192}})).toBe("level:12")
        expect(announcementKeyOf(start)).toBe("battle:entry-1")
        expect(announcementKeyOf(teaser)).toBe("teaser:season-0/finale")
        expect(announcementKeyOf(clip)).toBe("clip:post-1")
        expect(announcementKeyOf(flagMission)).toBe("flagMission:8b4a8dc8")
        expect(announcementKeyOf({kind: "ask", ask: "tiktok"})).toBe("ask:tiktok")
        expect(announcementKeyOf(round)).toBe("round:0:5:3")
        expect(announcementKeyOf(over)).toBe("over:0:battle:entry-1:over")
        expect(announcementKeyOf(results)).toBe("results:0:results:entry-1")
    })

    it("queue in the order they arrive", () => {
        const queue = announced(announced(announced([], round), unlock), start)
        expect(queue).toEqual([round, unlock, start])
    })

    it("queue a battle's debrief before the season's results, whatever arrives between", () => {
        const queue = announced(announced(announced([], over), unlock), results)
        expect(queue).toEqual([over, unlock, results])
    })

    it("are announced once", () => {
        const queue = announced([unlock, round], {kind: "round", closed: {...closed}})
        expect(queue).toEqual([unlock, round])
    })

    it("close in every tab when they come from the account's or the flag's stream", () => {
        expect(closesInEveryTab(unlock)).toBe(true)
        expect(closesInEveryTab({kind: "level", level: {level: 12, xp: 18_700, levelXp: 18_634, nextLevelXp: 24_192}})).toBe(true)
        expect(closesInEveryTab(flagMission)).toBe(true)
        expect(closesInEveryTab({kind: "streak", moment: {kind: "extended", accountId: "a", from: 4, to: 5}})).toBe(true)
        expect(closesInEveryTab(round)).toBe(false)
        expect(closesInEveryTab(teaser)).toBe(false)
        expect(closesInEveryTab({kind: "ask", ask: "tiktok"})).toBe(false)
    })

    it("are withdrawn by their key, wherever they wait", () => {
        expect(withdrawn([round, unlock, start], "title:warlord")).toEqual([round, start])
        const queue = [round, start]
        expect(withdrawn(queue, "title:warlord")).toBe(queue)
    })
})
