import {PartialMessage, Timestamp} from "@bufbuild/protobuf"
import {Code, ConnectError} from "@connectrpc/connect"
import type {Decisions} from "../clients.ts"
import type {FakeAdmin} from "../fakeAdmin.ts"
import {
    DecisionFacts, GetDecisionPictureRequest, GetDecisionPictureResponse, GetDecisionRequest, GetDecisionResponse,
    ListDecisionsRequest, ListDecisionsResponse, ListTasksRequest, ListTasksResponse, MarkDecisionWrongRequest,
    MarkDecisionWrongResponse, TaskStats, WrongMark,
} from "../gen/grpc/arbitration/v1/admin_pb.ts"
import {Picture} from "../gen/grpc/arbitration/v1/decision_pb.ts"

export class FakeDecisions implements Decisions {
    readonly records: GetDecisionResponse[] = []
    readonly pictures = new Map<string, () => Promise<Picture>>()
    onMarked?: (facts: DecisionFacts) => void

    constructor(private admin: FakeAdmin) {}

    private newest() {
        return this.records.flatMap(record => record.facts ?? []).sort((a, b) =>
            Number((b.answeredAt?.seconds ?? 0n) - (a.answeredAt?.seconds ?? 0n)))
    }

    listTasks = (request: PartialMessage<ListTasksRequest>) => {
        const tasks = new Map<string, TaskStats>()
        for (const {taskName, mark, answeredAt, dollars} of this.newest()) {
            const task = tasks.get(taskName) ?? new TaskStats({taskName, lastDecisionAt: answeredAt})
            task.decisions++
            if (mark) task.markedWrong++
            task.dollars += dollars
            tasks.set(taskName, task)
        }
        return this.admin.answer("listTasks", request, new ListTasksResponse({tasks: [...tasks.values()]}))
    }

    listDecisions = (request: PartialMessage<ListDecisionsRequest>) => {
        const all = this.newest().filter(f => f.taskName === request.taskName &&
            (!request.subject || f.subject === request.subject) && (!request.markedWrongOnly || f.mark))
        const start = Number(request.cursor || 0)
        const end = start + (request.limit || 50)
        return this.admin.answer("listDecisions", request, new ListDecisionsResponse({
            decisions: all.slice(start, end).map(f => f.clone()), nextCursor: end < all.length ? String(end) : "",
        }))
    }

    private record(id?: string) {
        const record = this.records.find(r => r.facts?.decisionId === id)
        if (!record?.facts) throw new ConnectError("Decision not found", Code.NotFound)
        return record
    }

    getDecision = async (request: PartialMessage<GetDecisionRequest>) =>
        this.admin.answer("getDecision", request, this.record(request.decisionId).clone())

    getDecisionPicture = async (request: PartialMessage<GetDecisionPictureRequest>) => {
        const picture = this.pictures.get(request.decisionId + "/" + (request.position ?? 0))
        if (!picture) throw new ConnectError("Picture not found", Code.NotFound)
        return this.admin.answer("getDecisionPicture", request, new GetDecisionPictureResponse({picture: await picture()}))
    }

    markDecisionWrong = async (request: PartialMessage<MarkDecisionWrongRequest>) => {
        const {facts} = this.record(request.decisionId)
        await this.admin.answer("markDecisionWrong", request, undefined)
        if (facts && !facts.mark) {
            facts.mark = new WrongMark({note: request.note, learn: request.learn, markedAt: Timestamp.now()})
            this.onMarked?.(facts)
        }
        return new MarkDecisionWrongResponse({facts: facts?.clone()})
    }
}
