import {Timestamp} from "@bufbuild/protobuf"
import {textBody, wordsIn} from "../chat/said.ts"
import type {FakeAdmin} from "../fakeAdmin.ts"
import {GetCheatingCaseResponse} from "../gen/grpc/antibot/v1/admin_pb.ts"
import {GetDecisionResponse, Origin, ShownBlock} from "../gen/grpc/arbitration/v1/admin_pb.ts"
import {Picture} from "../gen/grpc/arbitration/v1/decision_pb.ts"
import {ModerationAction} from "../gen/grpc/chat/v1/admin_pb.ts"
import {MuteKind} from "../gen/grpc/chat/v1/chat_pb.ts"
import {SubmissionState} from "../gen/grpc/flags/v1/flags_pb.ts"
import {ReportOutcome} from "../gen/grpc/support/v1/admin_pb.ts"

const hour = 3_600_000
const text = (value: string) => new ShownBlock({kind: {case: "text", value}})
const picture = () => new ShownBlock({kind: {case: "picture", value: {mediaType: "image/png"}}})

// The demo's flags are SVGs. Serve the raster that the picture endpoint would return.
async function raster(url: string) {
    const image = new Image()
    image.src = url
    await image.decode()
    const canvas = document.createElement("canvas")
    canvas.width = 300
    canvas.height = 200
    canvas.getContext("2d")?.drawImage(image, 0, 0, 300, 200)
    const data = Uint8Array.from(atob(canvas.toDataURL().split(",")[1]), c => c.charCodeAt(0))
    return new Picture({mediaType: "image/png", data})
}

export function demoDecisions(admin: FakeAdmin, now: number) {
    const {decisions, reports, chat, flags} = admin
    const ago = (hours: number) => Timestamp.fromDate(new Date(now - hours * hour))
    const record = (decisionId: string, taskName: string, subject: string, hours: number, content: ShownBlock[], answer: object) =>
        new GetDecisionResponse({
            facts: {decisionId, taskName, subject, answeredAt: ago(hours), model: "Demo judge", dollars: 0.01275, origin: Origin.LIVE},
            instructions: [{text: "Read the case and give the reason for your decision."}],
            answerSchema: JSON.stringify({type: "object", required: Object.keys(answer)}), content,
            answer: JSON.stringify({content: [{type: "text", text: JSON.stringify(answer)}]}),
        })
    const flag = flags.submissions.find(s => s.id === "demo-sub-brittany")!
    const second = flags.submissions.find(s => s.id === "demo-sub-sardinia")!
    decisions.pictures.set("brittany/0", () => raster(flag.picture!.url))
    decisions.pictures.set("pictures/1", () => raster(flag.picture!.url))
    decisions.pictures.set("pictures/2", () => raster(second.picture!.url))
    decisions.records.push(record("brittany", "flags.submission", flag.id, 70, [
        picture(), text(JSON.stringify({name: flag.name, capital: flag.pin, flags_in_the_game: ["Savoie", "Sardinia", "Cornwall"]})),
    ], {verdict: "reject", reason: "exists", why: flag.judgement?.why}), record("pictures", "illustrations.compare", "Bretagne et Sardaigne", 1, [
        text("Ces deux drapeaux représentent-ils la même région ?"), picture(), picture(),
    ], {answer: "Non, la croix rouge distingue le second drapeau."}))

    const report = reports.find(r => r.id === "report-8")!
    const line = chat.find(m => m.messageId === report.messageId)!
    const actedAt = ago(3)
    const why = "An insult addressed to another player."
    line.removedAt = actedAt
    line.decisionId = "chat"
    if (report.decision) {
        report.decision.decisionId = line.decisionId
        report.decision.decidedAt = actedAt
        report.decision.comment = "Message removed, muted for a day."
    }
    const action = {accountId: line.accountId, actedAt, client: "Claude", decisionId: line.decisionId, reason: why}
    admin.moderation.unshift(new ModerationAction({
        ...action, actionId: "chat-remove", action: {case: "removal", value: {messageId: line.messageId, body: textBody(wordsIn(line.body))}},
    }), new ModerationAction({
        ...action, actionId: "chat-mute", action: {case: "mute", value: {kind: MuteKind.CHAT, duration: {seconds: 86400n}}},
    }))
    const transcript = [
        "Report for abuse in the chat.", "The message reported: [m2].",
        "[m1] Dec 2 09:00 World REPORTER: On prend la capitale ?",
        "[m2] Dec 2 09:01 World REPORTED: " + wordsIn(line.body),
        "[m3] Dec 2 09:02 World P1: On joue ensemble !",
    ].join("\n")
    decisions.records.push(record("chat", "chat.report", report.id, 3, [text(transcript)], {
        category: "insult", severe: false, offending: ["m2"], why,
    }), new GetDecisionResponse({
        facts: {decisionId: "erased", taskName: "chat.report", subject: "report-9", erasedAt: ago(5), answeredAt: ago(20), origin: Origin.BACKFILLED},
    }), new GetDecisionResponse({
        facts: {decisionId: "old", taskName: "chat.report", subject: "report-9", answeredAt: ago(48), origin: Origin.BACKFILLED,
            mark: {markedAt: ago(44), note: "Les joueurs se connaissent. " +
                "La conversation portait sur leur stratégie de jeu, sans menace ni insulte. ".repeat(4)}},
        content: [text("[m4] 12:45 World REPORTED: Attaque maintenant !")], answer: '{"category":"threat"}',
    }))

    const advice = new GetCheatingCaseResponse({
        reportId: "report-5", decisionId: "rotation", suggestion: "investigate", why: "Two accounts switched in under five seconds.",
    })
    admin.antibot.cheatingCases.set(advice.reportId, advice)
    decisions.records.push(record(advice.decisionId, "antibot.cheating_report", advice.reportId, 5, [text(JSON.stringify({
        window_hours: 24, accounts: [
            {label: "A1", takes: 410, active_seconds: 203, networks: 1},
            {label: "A2", takes: 532, active_seconds: 270, networks: 1},
        ], pairs: [{first: "A1", second: "A2", shared_seconds: 0, chance_seconds: 0.63, switches_under_60s: 3, shortest_gaps_seconds: [3, 5, 28]}],
    }))], {verdict: advice.suggestion, why: advice.why}))

    decisions.onMarked = ({decisionId}) => {
        if (decisionId === flag.judgement?.decisionId) {
            flag.state = SubmissionState.APPROVED
            flag.rejection = undefined
            flag.decidedAt = Timestamp.now()
        }
        if (decisionId === line.decisionId) {
            line.removedAt = undefined
            line.decisionId = ""
            if (report.decision) {
                report.decision.outcome = ReportOutcome.DISMISSED
                report.decision.comment = "Mute lifted, message restored."
            }
        }
    }
    return line
}
