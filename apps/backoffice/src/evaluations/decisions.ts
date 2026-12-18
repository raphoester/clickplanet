import {Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {Decision, Queue, ReviewItem} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"

export const tasks = [
    {task: Task.FLAG_SUBMISSION, label: "Flags", key: "flags"},
    {task: Task.CHAT_REPORT, label: "Chat", key: "chat"},
    {task: Task.CHEATING_REPORT, label: "Account rotation", key: "rotation"},
]

export const queues = [
    {queue: Queue.BLIND, label: "Blind review", key: "blind"},
    {queue: Queue.DISAGREEMENTS, label: "Disagreements", key: "disagreements"},
    {queue: Queue.REVIEWED, label: "Reviewed", key: "reviewed"},
    {queue: Queue.SKIPPED, label: "Set aside", key: "later"},
]

export function locationOf(opened: string) {
    const [subject, list, range, id = ""] = opened.split(".")
    return {
        task: tasks.find(t => t.key === subject)?.task ?? Task.FLAG_SUBMISSION,
        queue: queues.find(q => q.key === list)?.queue ?? Queue.BLIND,
        includeBackfilled: range === "history",
        id,
    }
}

export function link(task: Task, queue: Queue = Queue.BLIND, history = false, id = "") {
    const section = tasks.find(t => t.task === task)?.key ?? "flags"
    const list = queues.find(q => q.queue === queue)?.key ?? "blind"
    return [section, list, history ? "history" : "live", id].filter(Boolean).join(".")
}

export const decision: Record<Decision, string> = {
    [Decision.UNSPECIFIED]: "No decision",
    [Decision.APPROVE]: "Approve",
    [Decision.REJECT]: "Reject",
    [Decision.REVIEW]: "Leave for a person",
    [Decision.DISMISS]: "Dismiss",
    [Decision.ACT]: "Take action",
    [Decision.REMOVE]: "Remove only",
    [Decision.MUTE_15_MIN]: "Remove and mute 15 min",
    [Decision.MUTE_1_HOUR]: "Remove and mute 1 hour",
    [Decision.MUTE_24_HOURS]: "Remove and mute 24 hours",
    [Decision.INVESTIGATE]: "Investigate further",
    [Decision.CLEAR]: "No sign of rotation",
}

export function options(task: Task, item: ReviewItem) {
    switch (task) {
    case Task.FLAG_SUBMISSION:
        return [Decision.APPROVE, Decision.REJECT, Decision.REVIEW]
    case Task.CHAT_REPORT:
        return item.hasContext
            ? [Decision.DISMISS, Decision.REMOVE, Decision.MUTE_15_MIN, Decision.MUTE_1_HOUR, Decision.MUTE_24_HOURS, Decision.REVIEW]
            : [Decision.DISMISS, Decision.ACT, Decision.REVIEW]
    case Task.CHEATING_REPORT:
        return [Decision.INVESTIGATE, Decision.CLEAR, Decision.REVIEW]
    default:
        return []
    }
}

export function sourceOf(item: ReviewItem) {
    if (item.skipped) return "Set aside"
    switch (item.source) {
    case "moderation": return "Moderation outcome"
    case "blind": return "Blind review"
    case "correction": return "Revised review"
    default: return "Unreviewed"
    }
}

export function agrees(reference: Decision, answer: Decision) {
    return reference === answer || (reference === Decision.ACT && answer >= Decision.ACT && answer <= Decision.MUTE_24_HOURS)
}
