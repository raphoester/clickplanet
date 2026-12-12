// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, renderHook} from "@testing-library/react"
import {FlagSubmitter} from "../../backends/flags.ts"
import {MyFlags, Submission, toldOf} from "../../domain/flagSubmissions.ts"
import {NO_MARKS} from "../../domain/guides.ts"
import type {AccountState} from "../account/accountStore.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {FlagCatalog} from "../../domain/flags.ts"
import {newestNews, useNews} from "../news/newsStore.ts"
import {useFlags} from "./flagsStore.ts"
import {useFlagSubmissions, useFlagSubmissionsFeed, useVerdictReads, VERDICT_READ_EVERY_MS, VERDICT_READ_FOR_MS} from "./submissionsStore.ts"

const toldMarked = () => toldOf(useGuides.getState().marks)

const settled = () => act(() => new Promise((resolve) => setTimeout(resolve, 0)))

const submission = (id: string, changes: Partial<Submission> = {}): Submission => ({
    id, name: "Bavaria", flag: "", state: "waiting", submittedAt: 1, decidedAt: 1, paid: false, ...changes,
})

// Each flag a submission opened is held by its founder.
function submitterOf(...answers: Submission[][]): FlagSubmitter & {myFlags: ReturnType<typeof vi.fn>} {
    const myFlags = vi.fn(async () => {
        const submissions = answers.length > 1 ? answers.shift()! : answers[0]
        const held = submissions.filter(({state}) => state === "opened").map(({flag}) => ({code: flag}))
        return {submissions, held, credits: []}
    })
    return {myFlags, uploadPicture: vi.fn(), submitFlag: vi.fn(), appealSubmission: vi.fn(), setAnthem: vi.fn(), useCredit: vi.fn()}
}

const player: AccountState = {kind: "ready", offered: [], me: {linked: ["google"]}}
const guest: AccountState = {kind: "ready", offered: ["google"], me: {linked: []}}

function feed(submitter: FlagSubmitter, state: AccountState = player) {
    let notify!: () => void
    const account = {state: () => state, subscribe: (listener: () => void) => {
        notify = listener
        return () => {}
    }}
    const view = renderHook(() => useFlagSubmissionsFeed(submitter, account))
    return {...view, sign: (next: AccountState) => act(() => {
        state = next
        notify()
    })}
}

const BAVARIA = "r-k3p9x2ma0b"

const flagsRead = (closed: boolean) => useFlags.setState({
    read: true,
    catalog: FlagCatalog.BUILT_IN.withFlags([{code: BAVARIA, name: "Bavaria", closed}]),
})

beforeEach(() => {
    useFlags.setState({read: true})
    useGuides.setState({known: true, marks: NO_MARKS, unsent: []})
})

afterEach(() => {
    cleanup()
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
    useNews.setState(useNews.getInitialState(), true)
    useFlags.setState({openings: 0, read: false, catalog: FlagCatalog.BUILT_IN})
})

describe("the flag submissions feed", () => {
    it("reads a signed-in account's submissions at once, and again each time the flags stream opens", async () => {
        const submitter = submitterOf([submission("a")], [submission("a", {state: "rejected"})])
        feed(submitter)
        await settled()

        expect(useFlagSubmissions.getState().submissions.map(({state}) => state)).toEqual(["waiting"])
        expect(useFlagSubmissions.getState().who).toBe("player")

        act(() => useFlags.setState(({openings}) => ({openings: openings + 1})))
        await settled()

        expect(submitter.myFlags).toHaveBeenCalledTimes(2)
        expect(useFlagSubmissions.getState().submissions.map(({state}) => state)).toEqual(["rejected"])
    })

    it("reads nothing for a guest, and forgets the list once the account signs out", async () => {
        const submitter = submitterOf([submission("a")])
        const view = feed(submitter, guest)
        await settled()
        expect(submitter.myFlags).not.toHaveBeenCalled()
        expect(useFlagSubmissions.getState().who).toBe("guest")

        view.sign(player)
        await settled()
        expect(useFlagSubmissions.getState().submissions).toHaveLength(1)

        view.sign(guest)
        expect(useFlagSubmissions.getState().submissions).toEqual([])
    })

    it("forgets submissions, held flags and credits before a late read from a different linked buyer", async () => {
        let finish!: (value: MyFlags) => void
        const mine: MyFlags = {
            submissions: [submission("a", {state: "approved"})],
            held: [{code: BAVARIA}], credits: [{id: "coins:1", period: "month"}],
        }
        const myFlags = vi.fn<FlagSubmitter["myFlags"]>()
            .mockResolvedValueOnce(mine)
            .mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
            .mockResolvedValueOnce({submissions: [submission("b")], held: [], credits: []})
        const view = feed({...submitterOf(), myFlags})
        await settled()
        expect(useFlagSubmissions.getState()).toMatchObject(mine)
        expect(newestNews(useNews.getState())?.kind).toBe("submission")
        view.sign({...player, accountId: "a"})
        view.sign({...player, accountId: "a", me: {linked: ["google", "email"]}})
        expect(myFlags).toHaveBeenCalledOnce()
        const previous = useFlagSubmissions.getState().refresh()
        const queued = useFlagSubmissions.getState().refresh()
        view.sign({...player, accountId: "b"})
        expect(useFlagSubmissions.getState()).toMatchObject({who: "player", submissions: [], held: [], credits: [], read: false})
        expect(newestNews(useNews.getState())).toBeUndefined()
        expect(myFlags).toHaveBeenCalledTimes(3)
        await settled()
        finish(mine)
        expect(await previous).toBeUndefined()
        expect(await queued).toBeUndefined()
        expect(myFlags).toHaveBeenCalledTimes(3)
        expect(useFlagSubmissions.getState()).toMatchObject({submissions: [submission("b")], held: [], credits: [], read: true})
    })

    it("tells nothing before the account's marks are known, then what no browser told", async () => {
        useGuides.setState({known: false})
        feed(submitterOf([submission("a", {state: "approved"})]))
        await settled()
        expect(newestNews(useNews.getState())).toBeUndefined()

        act(() => useGuides.setState({known: true}))
        const approved = newestNews(useNews.getState())
        expect(approved?.kind === "submission" && approved.submission.state).toBe("approved")
    })

    it("tells a decision on the news line once, remembered by submission across loads", async () => {
        const approved = [submission("a", {state: "approved"})]
        const first = feed(submitterOf(approved))
        await settled()

        const told = newestNews(useNews.getState())
        expect(told?.kind === "submission" && told.submission.state).toBe("approved")
        expect(toldMarked()).toEqual({a: "approved"})

        first.unmount()
        useNews.setState(useNews.getInitialState(), true)
        feed(submitterOf(approved))
        await settled()
        expect(newestNews(useNews.getState())).toBeUndefined()

        act(() => useFlagSubmissions.setState({
            submissions: [submission("a", {state: "opened", flag: "r-k3p9x2ma0b"})], held: [{code: "r-k3p9x2ma0b"}], credits: [],
        }))
        const opened = newestNews(useNews.getState())
        expect(opened?.kind === "submission" && opened.submission.state).toBe("opened")
    })

    it("tells a flag the account opened closed, once, and nothing before the list of flags is read", async () => {
        useFlags.setState({read: false})
        feed(submitterOf([submission("a", {state: "opened", flag: BAVARIA})]))
        await settled()
        expect(newestNews(useNews.getState())).toBeUndefined()

        act(() => flagsRead(false))
        const opened = newestNews(useNews.getState())
        expect(opened?.kind === "submission" && opened.submission.state).toBe("opened")

        useNews.setState(useNews.getInitialState(), true)
        act(() => flagsRead(true))
        const closed = newestNews(useNews.getState())
        expect(closed?.kind === "submission" && closed.submission.state).toBe("closed")
        expect(toldMarked()).toEqual({a: "closed"})

        useNews.setState(useNews.getInitialState(), true)
        act(() => flagsRead(true))
        expect(newestNews(useNews.getState())).toBeUndefined()
    })

    it("reads the submissions again when a flag the account holds closes or comes back, and for no other flag", async () => {
        flagsRead(false)
        const submitter = submitterOf([submission("a", {state: "opened", flag: BAVARIA})])
        feed(submitter)
        await settled()
        expect(submitter.myFlags).toHaveBeenCalledTimes(1)

        act(() => useFlags.setState(({catalog}) => ({catalog: catalog.withFlags([{code: "r-0000000002", name: "Tyrol", closed: true}])})))
        await settled()
        expect(submitter.myFlags).toHaveBeenCalledTimes(1)

        act(() => flagsRead(true))
        await settled()
        expect(submitter.myFlags).toHaveBeenCalledTimes(2)

        act(() => flagsRead(false))
        await settled()
        expect(submitter.myFlags).toHaveBeenCalledTimes(3)
    })

    it("tells nothing for a submission that waits", async () => {
        feed(submitterOf([submission("w")]))
        await settled()
        expect(newestNews(useNews.getState())).toBeUndefined()
    })

    it("tells nothing of a flag the account no longer holds: another player claimed it", async () => {
        flagsRead(true)
        feed(submitterOf([submission("a", {state: "opened", flag: BAVARIA})]))
        await settled()
        useNews.setState(useNews.getInitialState(), true)

        act(() => useFlagSubmissions.setState({held: []}))
        act(() => flagsRead(false))

        expect(newestNews(useNews.getState())).toBeUndefined()
    })

    it("puts a submission sent first, before the next read says it", async () => {
        feed(submitterOf([submission("a", {state: "rejected"})]))
        await settled()

        act(() => useFlagSubmissions.getState().submitted(submission("b")))

        expect(useFlagSubmissions.getState().submissions.map(({id}) => id)).toEqual(["b", "a"])
    })

    it("puts a change sent in the place of the submission it replaced", async () => {
        feed(submitterOf([submission("a"), submission("x", {state: "rejected"})]))
        await settled()

        act(() => useFlagSubmissions.getState().submitted(submission("b"), "a"))

        expect(useFlagSubmissions.getState().submissions.map(({id}) => id)).toEqual(["b", "x"])
    })
})

describe("the verdict reads", () => {
    afterEach(() => vi.useRealTimers())

    it("read the submissions every 3 seconds while one waits, for two minutes at most", () => {
        vi.useFakeTimers()
        const refresh = vi.fn()
        useFlagSubmissions.setState({refresh})
        const {rerender, unmount} = renderHook(({waiting}: {waiting: boolean}) => useVerdictReads(waiting), {initialProps: {waiting: true}})

        vi.advanceTimersByTime(VERDICT_READ_EVERY_MS * 2)
        expect(refresh).toHaveBeenCalledTimes(2)

        rerender({waiting: false})
        vi.advanceTimersByTime(VERDICT_READ_EVERY_MS * 3)
        expect(refresh, "no read once it is decided").toHaveBeenCalledTimes(2)

        rerender({waiting: true})
        vi.advanceTimersByTime(VERDICT_READ_FOR_MS + VERDICT_READ_EVERY_MS * 5)
        expect(refresh).toHaveBeenCalledTimes(2 + VERDICT_READ_FOR_MS / VERDICT_READ_EVERY_MS - 1)
        unmount()
        useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
    })
})
