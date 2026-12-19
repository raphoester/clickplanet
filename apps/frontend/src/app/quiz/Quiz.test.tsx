// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"

import {BonusLostError, QuizMaster} from "../../backends/backend.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import {BonusReward, CHARGE_KINDS} from "../../domain/bonus.ts"
import {useBonus} from "../bonus/bonusStore.ts"
import {BASIC_BONUSES} from "../../testdata/bonusRules.ts"
import {QuizOffer, QuizOutcome, QuizQuestion} from "../../domain/quiz.ts"
import Quiz, {QUIZ_BOTTOM} from "./Quiz.tsx"
import {RESULT_MS, REWARD_WAIT_MS, useQuiz} from "./quizStore.ts"
import {useQuizMaster} from "./useQuizMaster.ts"

const BANNER_MS = 20_000
const ANSWER_MS = 5_000

const QUESTION: QuizQuestion = {
    text: "What is the capital of Estonia?",
    choices: ["Riga", "Tallinn", "Vilnius"],
    deadline: 0,
    window: ANSWER_MS,
}

class FakeMaster implements QuizMaster {
    private listeners: ((offer: QuizOffer) => void)[] = []
    private rewardListeners: ((reward: BonusReward) => void)[] = []

    public opened: string[] = []
    public answered: {token: string, choice: number, countryId: string}[] = []

    public open: (token: string) => Promise<QuizQuestion> = () =>
        Promise.resolve({...QUESTION, deadline: performance.now() + ANSWER_MS})

    public outcome: QuizOutcome = {correct: true, correctChoice: 1}

    listenForQuizzes(onOffered: (offer: QuizOffer) => void): () => void {
        this.listeners.push(onOffered)
        return () => {
            this.listeners = this.listeners.filter((listener) => listener !== onOffered)
        }
    }

    openQuiz(token: string): Promise<QuizQuestion> {
        this.opened.push(token)
        return this.open(token)
    }

    answerQuiz(token: string, choice: number, countryId: string): Promise<QuizOutcome> {
        this.answered.push({token, choice, countryId})
        return Promise.resolve(this.outcome)
    }

    listenForRewards(onRewarded: (reward: BonusReward) => void): () => void {
        this.rewardListeners.push(onRewarded)
        return () => {
            this.rewardListeners = this.rewardListeners.filter((listener) => listener !== onRewarded)
        }
    }

    reward(reward: BonusReward) {
        this.rewardListeners.forEach((listener) => listener(reward))
    }

    offer(token = "t1") {
        const offer: QuizOffer = {token, expiresAt: performance.now() + BANNER_MS}
        this.listeners.forEach((listener) => listener(offer))
    }

    listening(): boolean {
        return this.listeners.length > 0
    }
}

const silent: PlaySound = () => {}

function Harness({master, country = "bg", playSound = silent}: {
    master: QuizMaster,
    country?: string,
    playSound?: PlaySound,
}) {
    useQuizMaster(master, country, playSound)
    return <Quiz/>
}

async function settle() {
    await act(async () => {
        await Promise.resolve()
        await Promise.resolve()
    })
}

describe("Quiz", () => {
    let master: FakeMaster

    beforeEach(() => {
        vi.useFakeTimers({shouldAdvanceTime: true})
        master = new FakeMaster()
    })

    afterEach(() => {
        cleanup()
        useQuiz.setState({state: {phase: "idle"}, link: undefined})
        useBonus.setState(useBonus.getInitialState(), true)
        vi.useRealTimers()
    })

    it("shows nothing until the server offers one", () => {
        render(<Harness master={master}/>)

        expect(screen.queryByRole("button")).toBeNull()
    })

    it("gives nothing away about the question it is offering", () => {
        render(<Harness master={master}/>)
        act(() => master.offer())

        const banner = screen.getByRole("button")
        expect(banner.textContent).not.toMatch(/Estonia|Tallinn|Riga|Vilnius/)
        expect(banner.querySelector(".country-flag")).toBeNull()
        expect(screen.queryByText(QUESTION.text)).toBeNull()
    })

    it("reads the question only when the banner is pressed", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())

        expect(master.opened).toEqual([])

        fireEvent.click(screen.getByRole("button"))
        await settle()

        expect(master.opened).toEqual(["t1"])
        expect(screen.getByText(QUESTION.text)).toBeTruthy()
        QUESTION.choices.forEach((choice) => expect(screen.getByRole("button", {name: choice})).toBeTruthy())
    })

    it("opens once however many times the banner is pressed", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())

        const banner = screen.getByRole("button")
        fireEvent.click(banner)
        fireEvent.click(banner)
        await settle()

        expect(master.opened).toEqual(["t1"])
    })

    it("takes the banner away by itself if nobody presses it", () => {
        render(<Harness master={master}/>)
        act(() => master.offer())

        act(() => void vi.advanceTimersByTime(BANNER_MS + 100))

        expect(screen.queryByRole("button")).toBeNull()
    })

    it("sends the answer for the flag the player is on now", async () => {
        render(<Harness master={master} country="bg"/>)
        act(() => master.offer())

        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()

        expect(master.answered).toEqual([{token: "t1", choice: 1, countryId: "bg"}])
    })

    it("updates the prize reel as soon as the battle turns off bonus kinds", () => {
        const {container} = render(<Harness master={master}/>)
        act(() => master.offer())
        expect(container.querySelector(".quiz-kind--rally")).toBeTruthy()
        act(() => useBonus.getState().setRules(BASIC_BONUSES))
        expect(container.querySelectorAll(".quiz-prize-face img")).toHaveLength(3)
        for (const kind of ["bomb", "spreadClicks", "encloseClicks"]) expect(container.querySelector(`.quiz-kind--${kind}`)).toBeTruthy()
    })

    it("says what a right answer won once planet tells the grant", async () => {
        const {container} = render(<Harness master={master}/>)
        act(() => master.offer())
        const reel = container.querySelectorAll(".quiz-prize-face img")
        expect(reel).toHaveLength(CHARGE_KINDS.length)
        const refill = container.querySelector(".quiz-kind--refill img")!.getAttribute("src")
        expect(refill).toContain("refill.svg")
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()

        expect(screen.getByText("Correct!")).toBeTruthy()
        expect(screen.queryByText("Refill")).toBeNull()

        act(() => master.reward({kind: "refill", refills: 1}))

        expect(screen.getByText("Refill")).toBeTruthy()
        expect(container.querySelector(".quiz-prize--won img")!.getAttribute("src")).toBe(refill)
    })

    it("takes a grant that comes before the answer is back as the right answer's", async () => {
        let answered: (outcome: QuizOutcome) => void = () => {}
        master.answerQuiz = () => new Promise((resolve) => { answered = resolve })
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        act(() => master.reward({kind: "refill", refills: 1}))
        await act(async () => answered({correct: true, correctChoice: 1}))

        expect(screen.getByText("Refill")).toBeTruthy()
    })

    it("names the kind a right answer won when its slot was full and kept none", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()
        act(() => master.reward({kind: "shields", shields: 0}))

        expect(screen.getByText("Shield")).toBeTruthy()
    })

    it("says only that the answer was right when no grant comes", async () => {
        const {container} = render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()
        act(() => vi.advanceTimersByTime(REWARD_WAIT_MS))

        expect(screen.getByText("Correct!")).toBeTruthy()
        expect(container.querySelector(".quiz-reward, .quiz-reward-detail")).toBeNull()
    })

    it("still goes away by itself once the reward came", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()
        act(() => master.reward({kind: "refill", refills: 1}))
        act(() => vi.advanceTimersByTime(RESULT_MS))

        expect(screen.queryByText("Correct!")).toBeNull()
    })

    it("takes no grant for a wrong answer", async () => {
        master.outcome = {correct: false, correctChoice: 1}
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Riga"}))
        await settle()
        act(() => master.reward({kind: "refill", refills: 1}))

        expect(screen.queryByText("Refill")).toBeNull()
    })

    it("says which one was right when it was not the one pressed", async () => {
        master.outcome = {correct: false, correctChoice: 1}

        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Riga"}))
        await settle()

        expect(screen.getByText("Not quite")).toBeTruthy()
        expect(screen.getByText("Tallinn")).toBeTruthy()
    })

    it("shows the choices again with the answer, and none of them can be pressed", async () => {
        master.outcome = {correct: false, correctChoice: 1}

        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Riga"}))
        await settle()

        expect(screen.getAllByRole("button")).toEqual([screen.getByRole("button", {name: "Close"})])
        expect(screen.getAllByRole("listitem").map((item) => item.textContent)).toEqual([
            "Riga, your pick",
            "Tallinn, the answer",
            "CVilnius",
        ])
    })

    it("takes no answer once a choice is pressed", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Riga"}))

        screen.getAllByRole("button").forEach((choice) => expect((choice as HTMLButtonElement).disabled).toBe(true))
        await settle()
    })

    it("answers nothing, and learns the answer, when the time runs out", async () => {
        master.outcome = {correct: false, correctChoice: 1}

        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        await act(async () => {
            vi.advanceTimersByTime(ANSWER_MS + 100)
            await Promise.resolve()
        })
        await settle()

        expect(master.answered).toEqual([{token: "t1", choice: 3, countryId: "bg"}])
        expect(screen.getByText("Out of time")).toBeTruthy()
        expect(screen.getByText("Tallinn")).toBeTruthy()
    })

    it("ends the question as soon as another window takes the focus, and says the quiz was left", async () => {
        master.outcome = {correct: false, correctChoice: 1}

        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        act(() => void window.dispatchEvent(new FocusEvent("blur")))
        await settle()

        expect(master.answered).toEqual([{token: "t1", choice: 3, countryId: "bg"}])
        expect(screen.getByText("You left the quiz")).toBeTruthy()
        expect(screen.getByText("Tallinn")).toBeTruthy()
    })

    it("ends the question when the tab is hidden", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        const visibility = vi.spyOn(document, "visibilityState", "get").mockReturnValue("hidden")
        act(() => void document.dispatchEvent(new Event("visibilitychange")))
        visibility.mockRestore()
        await settle()

        expect(master.answered).toEqual([{token: "t1", choice: 3, countryId: "bg"}])
    })

    it("does not end the question when the focus moves inside the page", async () => {
        render(<><Harness master={master}/><input aria-label="chat"/></>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        const field = screen.getByRole("textbox", {name: "chat"})
        act(() => field.focus())
        act(() => field.blur())
        await settle()

        expect(master.answered).toEqual([])
        expect(screen.getByText(QUESTION.text)).toBeTruthy()
    })

    it("does not take back an answer given before the focus left", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        act(() => void window.dispatchEvent(new FocusEvent("blur")))
        await settle()

        expect(master.answered).toEqual([{token: "t1", choice: 1, countryId: "bg"}])
        expect(screen.getByText("Correct!")).toBeTruthy()
    })

    it("keeps the result of a quiz left until the player is back to read it", async () => {
        master.outcome = {correct: false, correctChoice: 1}
        const focused = vi.spyOn(document, "hasFocus").mockReturnValue(false)

        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        act(() => void window.dispatchEvent(new FocusEvent("blur")))
        await settle()
        act(() => void vi.advanceTimersByTime(RESULT_MS * 3))

        expect(screen.getByText("You left the quiz")).toBeTruthy()

        focused.mockReturnValue(true)
        act(() => void window.dispatchEvent(new FocusEvent("focus")))
        act(() => void vi.advanceTimersByTime(RESULT_MS + 100))

        expect(screen.queryByText("You left the quiz")).toBeNull()
        focused.mockRestore()
    })

    it("answers once, however many choices are pressed", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Riga"}))
        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()

        expect(master.answered).toHaveLength(1)
    })

    it("does not answer again when the clock runs out on a question already answered", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()

        act(() => void vi.advanceTimersByTime(ANSWER_MS + 100))

        expect(master.answered).toHaveLength(1)
    })

    it("clears the result by itself", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()

        act(() => void vi.advanceTimersByTime(RESULT_MS + 100))

        expect(screen.queryByText("Correct!")).toBeNull()
    })

    it("clears the result at once when it is closed", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Close"}))

        expect(screen.queryByText("Correct!")).toBeNull()
        expect(useQuiz.getState().state.phase).toBe("idle")
    })

    it("lets the next banner in when a closed result's own timer runs out", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer("t1"))
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()
        fireEvent.click(screen.getByRole("button", {name: "Close"}))

        act(() => master.offer("t2"))
        act(() => void vi.advanceTimersByTime(RESULT_MS + 100))

        expect(screen.getByRole("button", {name: /Answer a question/})).toBeTruthy()
    })

    it("leaves nothing on screen when the banner got away before it opened", async () => {
        master.open = () => Promise.reject(new BonusLostError())

        render(<Harness master={master}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        expect(screen.queryByRole("button")).toBeNull()
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("does not replace a question already running with a new banner", async () => {
        render(<Harness master={master}/>)
        act(() => master.offer("t1"))
        fireEvent.click(screen.getByRole("button"))
        await settle()

        act(() => master.offer("t2"))

        expect(screen.getByText(QUESTION.text)).toBeTruthy()
        expect(screen.queryByRole("button", {name: /Answer a question/})).toBeNull()
    })

    it("stops listening when it goes away", () => {
        const {unmount} = render(<Harness master={master}/>)
        expect(master.listening()).toBe(true)

        unmount()

        expect(master.listening()).toBe(false)
    })

    it("makes room at the top: its bottom edge is published while it shows, and cleared when it goes", async () => {
        const box = vi.spyOn(HTMLElement.prototype, "getBoundingClientRect")
            .mockReturnValue({bottom: 300, width: 440, height: 290} as DOMRect)
        const edge = () => document.documentElement.style.getPropertyValue(QUIZ_BOTTOM)
        render(<Harness master={master}/>)
        expect(edge()).toBe("")

        act(() => master.offer())
        expect(edge()).toBe("300px")

        fireEvent.click(screen.getByRole("button"))
        await settle()
        expect(screen.getByRole("dialog")).toBeTruthy()
        expect(edge()).toBe("300px")

        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()
        expect(edge()).toBe("300px")

        fireEvent.click(screen.getByRole("button", {name: "Close"}))
        expect(edge()).toBe("")
        box.mockRestore()
    })

    it("is heard when the banner arrives, and again when the answer lands", async () => {
        const played = vi.fn()
        render(<Harness master={master} playSound={played}/>)

        act(() => master.offer())
        expect(played).toHaveBeenCalledWith("quiz")

        fireEvent.click(screen.getByRole("button"))
        await settle()
        fireEvent.click(screen.getByRole("button", {name: "Tallinn"}))
        await settle()

        expect(played).toHaveBeenCalledWith("quizRight")
    })

    it("has its own sound for an answer that was not right", async () => {
        master.outcome = {correct: false, correctChoice: 1}

        const played = vi.fn()
        render(<Harness master={master} playSound={played}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        fireEvent.click(screen.getByRole("button", {name: "Riga"}))
        await settle()

        expect(played).toHaveBeenCalledWith("quizWrong")
        expect(played).not.toHaveBeenCalledWith("quizRight")
    })

    it("says the same thing when the time runs out as when the answer was wrong", async () => {
        master.outcome = {correct: false, correctChoice: 1}

        const played = vi.fn()
        render(<Harness master={master} playSound={played}/>)
        act(() => master.offer())
        fireEvent.click(screen.getByRole("button"))
        await settle()

        await act(async () => {
            vi.advanceTimersByTime(ANSWER_MS + 100)
            await Promise.resolve()
        })
        await settle()

        expect(played).toHaveBeenCalledWith("quizWrong")
    })
})
