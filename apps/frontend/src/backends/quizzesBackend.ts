import {Code, ConnectError, PromiseClient} from "@connectrpc/connect"
import {v4 as generateUUID} from "uuid"
import {QuizService} from "../gen/grpc/quizzes/v1/quizzes_connect.ts"
import {QuizEvent} from "../gen/grpc/quizzes/v1/quizzes_pb.ts"
import {BonusReward} from "../domain/bonus.ts"
import {QuizOffer, QuizOutcome, QuizQuestion} from "../domain/quiz.ts"
import {GrantSource, QuizMaster, SessionSource} from "./backend.ts"
import {now as budgetNow} from "./clickBudget.ts"
import {asBonusError} from "./planetBackend.ts"
import {NoSession, SESSION_HEADER, SessionProvider} from "./session.ts"
import {WorldOffers} from "./worldOffers.ts"

export function quizOf(event: QuizEvent, at = budgetNow(), serverNow = Date.now()): QuizOffer | undefined {
    if (event.event.case !== "quizOffered") return undefined

    const offered = event.event.value
    const left = Number(offered.expiresAtUnixMs) - serverNow
    if (left <= 0) return undefined

    return {
        token: offered.token,
        expiresAt: at + left,
    }
}

// The quizzes asked of the page, on a stream of their own. The quizzes pay nothing: a right answer's reward is a grant
// on planet's stream, which the grants say.
export class QuizzesBackend implements QuizMaster {
    private readonly quizCallbacks = new Map<string, (offer: QuizOffer) => void>()
    private readonly offers: WorldOffers<QuizEvent>

    constructor(
        private client: PromiseClient<typeof QuizService>,
        private grants: GrantSource,
        sessions: SessionSource,
        private session: SessionProvider = new NoSession(),
    ) {
        let serverOffset: number | undefined
        this.offers = new WorldOffers(
            session, sessions,
            options => client.listenForEvents({}, options),
            event => {
                // A buffered frame can only be late. Keep the least delayed reading, starting with the first heartbeat.
                const at = budgetNow()
                if (event.sentAtUnixMs > 0n) {
                    serverOffset = Math.max(serverOffset ?? -Infinity, Number(event.sentAtUnixMs) - at)
                }
                const offer = quizOf(event, at, serverOffset === undefined ? undefined : at + serverOffset)
                if (offer) this.quizCallbacks.forEach(callback => callback(offer))
            },
            "quiz events",
        )
    }

    public sleepWorld(asleep: boolean) {
        this.offers.sleepWorld(asleep)
    }

    public close() {
        this.offers.close()
        this.quizCallbacks.clear()
    }

    public listenForQuizzes(onOffered: (offer: QuizOffer) => void): () => void {
        const id = generateUUID()
        this.quizCallbacks.set(id, onOffered)

        return () => this.quizCallbacks.delete(id)
    }

    public listenForRewards(onRewarded: (reward: BonusReward) => void): () => void {
        return this.grants.listenForGrants((rewards) => rewards.forEach(onRewarded))
    }

    public async openQuiz(token: string): Promise<QuizQuestion> {
        try {
            return await this.open(token)
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw asBonusError(e)

            this.session.invalidate()

            try {
                return await this.open(token)
            } catch (retried) {
                throw asBonusError(retried)
            }
        }
    }

    private async open(token: string): Promise<QuizQuestion> {
        const sessionToken = await this.session.token()

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        const at = budgetNow()
        const wallClock = Date.now()
        const res = await this.client.openQuiz({token}, {headers})
        // Estimate the return trip as half the round trip. Only an older server needs the device's date.
        const deadline = res.leftMs === undefined
            ? at + (Number(res.deadlineUnixMs) - wallClock)
            : (at + budgetNow()) / 2 + Number(res.leftMs)
        this.offers.followSession(sessionToken)

        return {
            text: res.question,
            choices: [...res.choices],
            deadline,
            window: res.answerSeconds * 1000,
        }
    }

    public async answerQuiz(token: string, choice: number, countryId: string): Promise<QuizOutcome> {
        const sessionToken = await this.session.token()

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        let res
        try {
            res = await this.client.answerQuiz({token, choice, countryId}, {headers})
        } catch (e) {
            throw asBonusError(e)
        }
        this.offers.followSession(sessionToken)

        return {correct: res.correct, correctChoice: res.correctChoice}
    }
}
