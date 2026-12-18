import {PartialMessage, Timestamp} from "@bufbuild/protobuf"
import {Code, ConnectError} from "@connectrpc/connect"
import type {Evaluations} from "../clients.ts"
import type {FakeAdmin} from "../fakeAdmin.ts"
import {Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {
    Decision, GetEvaluationOverviewRequest, GetEvaluationOverviewResponse, GetEvaluationRequest, GetEvaluationResponse,
    GetOpinionRequest, GetOpinionResponse, ListEvaluationsRequest, ListEvaluationsResponse, Queue, ReviewEvaluationRequest,
    ReviewEvaluationResponse, Scorecard,
} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"
import {agrees} from "./decisions.ts"

type Example = {data: GetEvaluationResponse, original: Decision, opinion?: Decision, reason: string, subject?: string}

export class FakeEvaluations implements Evaluations {
    readonly cases: Example[] = []
    opinion = new GetOpinionResponse()

    constructor(private admin: FakeAdmin) {}

    getEvaluationOverview = (request: PartialMessage<GetEvaluationOverviewRequest>) =>
        this.admin.answer("getEvaluationOverview", request, new GetEvaluationOverviewResponse({
            flagDisagreements: this.list(Task.FLAG_SUBMISSION, false).score.disagreements,
            chatDisagreements: this.list(Task.CHAT_REPORT, false).score.disagreements,
        }))

    private list(task: Task, history: boolean, queue = Queue.BLIND) {
        const score = new Scorecard({original: {}, independent: {}, senior: {}})
        const items = []
        for (const {data, original, opinion} of this.cases) {
            const item = data.item
            if (data.task !== task || !item) continue
            if (item.backfilled) score.backfilled++
            if (item.backfilled && !history) continue
            score.cases++
            if (opinion) score.opinions++
            if (original === Decision.REVIEW) score.deferred++
            let group = Queue.BLIND
            if (item.skipped) {
                group = Queue.SKIPPED
                score.skipped++
            } else if (item.reference) {
                group = Queue.REVIEWED
                score.reviewed++
                if (item.source === "moderation") score.imported++
                if (item.pinned) score.pinned++
                if (original && score.original) {
                    score.original.total++
                    if (agrees(item.reference, original)) score.original.correct++
                    if (original !== Decision.REVIEW) {
                        score.original.decided++
                        if (agrees(item.reference, original)) score.original.decidedCorrect++
                    }
                }
                if (opinion && score.senior) {
                    score.senior.total++
                    if (agrees(item.reference, opinion)) score.senior.correct++
                    if (opinion !== Decision.REVIEW) {
                        score.senior.decided++
                        if (agrees(item.reference, opinion)) score.senior.decidedCorrect++
                    }
                }
            } else if (opinion && original && original !== Decision.REVIEW && original !== opinion) {
                group = Queue.DISAGREEMENTS
                score.disagreements++
            } else score.blind++
            if (group === queue) items.push(item.clone())
        }
        return {items, score}
    }

    listEvaluations = (request: PartialMessage<ListEvaluationsRequest>) =>
        this.admin.answer("listEvaluations", request, new ListEvaluationsResponse({
            ...this.list(request.task ?? Task.FLAG_SUBMISSION, !!request.includeBackfilled, request.queue),
            enabled: true, model: "Example judge", seniorModel: "Example reviewer", monthLimit: 2, arbitrationLimit: 10,
        }))

    getEvaluation = (request: PartialMessage<GetEvaluationRequest>) => {
        const example = this.cases.find(c => c.data.item?.id === request.id)
        if (!example) return Promise.reject(new ConnectError("missing", Code.NotFound))
        return this.admin.answer("getEvaluation", request, example.data.clone())
    }

    reviewEvaluation = async (request: PartialMessage<ReviewEvaluationRequest>) => {
        const example = this.cases.find(c => c.data.item?.id === request.id)
        const item = example?.data.item
        if (!example || !item) throw new ConnectError("missing", Code.NotFound)
        if (request.revision !== item.revision) throw new ConnectError("changed", Code.Aborted)
        await this.admin.answer("reviewEvaluation", request, undefined)
        item.revision++
        item.skipped = !!request.skip
        if (!item.skipped) {
            item.source = item.reference ? "correction" : "blind"
            item.reference = request.reference ?? Decision.UNSPECIFIED
            item.original = example.original
            item.opinion = example.opinion ?? Decision.UNSPECIFIED
            item.pinned = !!request.pinned
            example.data.explanation = example.reason
            example.data.subject = example.subject ?? ""
            example.data.note = request.note ?? ""
        }
        return new ReviewEvaluationResponse({review: example.data.clone()})
    }

    getOpinion = (request: PartialMessage<GetOpinionRequest>) => this.admin.answer("getOpinion", request, this.opinion.clone())

    seed(now: number) {
        const capturedAt = Timestamp.fromDate(new Date(now - 3_600_000))
        this.cases.push({
            data: new GetEvaluationResponse({
                task: Task.FLAG_SUBMISSION, item: {id: "flag-a", canPin: true, capturedAt},
                evidence: {blocks: [
                    {kind: {case: "picture", value: {mediaType: "image/png", data: Uint8Array.from(atob(FLAG), c => c.charCodeAt(0))}}},
                    {kind: {case: "text", value: 'The flag sent, its picture above:\n{"name":"Sun Bay","capital":{"latitude":43.1,"longitude":5.9},"flags_in_the_game":["Bavaria","Brittany","Sardinia"]}'}},
                ]},
            }),
            original: Decision.APPROVE, reason: "A distinct design and name.",
        }, {
            data: new GetEvaluationResponse({
                task: Task.CHAT_REPORT, item: {id: "chat-a", hasContext: true, canPin: true, capturedAt},
                summary: "Previous 7 days · 1 chat offence · 0 GIF offences",
                evidence: {blocks: [{kind: {case: "text", value: "The message reported: [m2].\n[m1] 12:01 world REPORTER: Let's play!\n[m2] 12:02 world REPORTED: Meet at the bay."}}]},
            }),
            original: Decision.DISMISS, opinion: Decision.REVIEW, reason: "Game coordination.",
        }, {
            data: new GetEvaluationResponse({
                task: Task.CHEATING_REPORT, item: {id: "rotation-a", capturedAt},
                evidence: {blocks: [{kind: {case: "text", value: JSON.stringify({
                    window_hours: 72, accounts: [
                        {label: "A1", takes: 204, active_seconds: 114, networks: 1},
                        {label: "A2", takes: 179, active_seconds: 78, networks: 1},
                    ], pairs: [{first: "A1", second: "A2", shared_seconds: 0, chance_seconds: 0.034,
                        switches_under_60s: 9, shortest_gaps_seconds: [2, 4, 5]}],
                })}}]},
            }),
            original: Decision.UNSPECIFIED, opinion: Decision.INVESTIGATE, reason: "",
        })
    }
}

// A tiny synthetic test flag.
const FLAG = "iVBORw0KGgoAAAANSUhEUgAAAQ4AAAC0AgMAAAAY+SqRAAAACVBMVEUfa5T/8MDbUSysBUUSAAACQElEQVR4nOzWMZKrMBCEYS1VTsh9CU7BEQjQ/TruU74CVizPNcIapkMNkSXqN/pISN8nn7OUJff8lETOc1lzz6skci5L/nmXRF7Lkn86SSfpJJ2kk7SRvH1HM0mcyibJyylkknhfuEXy+3Tl5/exSF6fx3tC8v6sPiZxoNyQtKPckDSj3JE0o5gk3ohFkqy1uytn41+dEZPksliW/CTeiEnijZgkzohJ4j2OSZJeZtpH4o2YJM6ITeKMXO6uLM9PSZxvxybxRX4qj+2KVEh8kQqJL1IhSakSt64aiStSI7mc8+MJHSSuSM61e1+VY3pI/rbKwgOSlCrH9JCcexGS8ykjJOdm+fmIJKXKMSvHrtzb+PV4R9L6HXtL0vpFfU/SOPckjfOFpOn6SpJSJ+kknaSTdJJO0kluSCZ6BjZJ2XZHLiRD2XZHLiRj2XZHHpMQAhJCQEIISC6R5ySEgIQQkBACkr9IgIQQkBACEkJAckYiJISAhBCQEAKSEgmREAISQkBCCEh+IzESQkBCCEgIAckRCZIQAhJCQEIISPZIlIQQkBACEkJAskXCJISAhBCQEAISQkDyX2SmIDIIIusoiCyTIDJTEBkEkXUURJZJEJkpiAyCyDoKIsskiMwURAZBZB0FkWUSRGYKIoMgso6CyDIJIjMFkUEQWUdBZJkEkZmCSIzkiARJjkiQ5IgESY5IkGSPREn2SJRkj0RJ9kiUZIuESbZImGSLhEm2SJiESHESIsVJiBQnIVKchEhxEuLfAGF9/e4On/VOAAAAAElFTkSuQmCC"
