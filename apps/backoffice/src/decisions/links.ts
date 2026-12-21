import {hashOf} from "../navigation.ts"

export function decisionLink(decisionId: string) {
    return hashOf({page: "decisions", item: decisionId})
}

export function taskLink(task: string) {
    return hashOf({page: "decisions", item: "task/" + task})
}

export function subjectLink(task: string, subject: string) {
    if (!subject) return
    switch (task) {
    case "flags.submission": return hashOf({page: "submissions", item: subject})
    case "chat.report":
    case "antibot.cheating_report": return hashOf({page: "reports", item: subject})
    }
}
