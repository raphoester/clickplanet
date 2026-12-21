// @vitest-environment jsdom
import {Timestamp} from "@bufbuild/protobuf"
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {StrictMode} from "react"
import {afterEach, describe, expect, it, vi} from "vitest"
import {AT, FakeAdmin} from "../fakeAdmin.ts"
import {GetDecisionResponse, WrongMark} from "../gen/grpc/arbitration/v1/admin_pb.ts"
import {Picture} from "../gen/grpc/arbitration/v1/decision_pb.ts"
import {routeOf} from "../navigation.ts"
import {DecisionsView} from "./DecisionsView.tsx"
import {DecisionSource, WrongDecision} from "./WrongDecision.tsx"

afterEach(cleanup)

function decision(id = "one") {
    return new GetDecisionResponse({
        facts: {decisionId: id, subject: "subject-" + id, taskName: "nouveau/à vérifier", answeredAt: Timestamp.fromDate(AT), dollars: 0.001},
        content: [{kind: {case: "text", value: "Bonjour !"}}], instructions: [{text: "Be brief."}],
        answerSchema: '{"type":"string"}', answer: JSON.stringify({content: [{type: "text", text: "D’accord"}]}),
    })
}

function setup(mark?: WrongMark) {
    const admin = new FakeAdmin()
    const record = decision()
    record.facts!.mark = mark
    admin.decisions.records.push(record)
    const reload = vi.fn()
    render(<StrictMode><DecisionSource decisions={admin.decisions} onMarked={reload}>
        <WrongDecision id="one"/>
        <WrongDecision id=""/>
    </DecisionSource></StrictMode>)
    return {admin, reload}
}

describe("marking a decision", () => {
    it("asks once, starts with learning on and sends the operator's choice", async () => {
        const {admin, reload} = setup()
        expect(screen.getByRole("link", {name: "AI decision"}).getAttribute("href")).toBe("#/decisions/one")
        fireEvent.click(await screen.findByRole("button", {name: "Mark as wrong"}))
        const learn = screen.getByLabelText("Learn from that mistake") as HTMLInputElement
        expect(learn.checked).toBe(true)
        fireEvent.click(learn)
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "Une citation."}})
        expect(admin.askedFor("markDecisionWrong")).toEqual([])
        fireEvent.click(screen.getByRole("button", {name: "Yes, mark as wrong"}))
        expect((await screen.findByRole("status")).textContent).toContain("Une citation.")
        expect(admin.askedFor("markDecisionWrong")).toEqual([{decisionId: "one", learn: false, note: "Une citation."}])
        expect(reload).toHaveBeenCalledOnce()
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("keeps an overlong note editable and counts Unicode characters as the server does", async () => {
        const {admin} = setup()
        fireEvent.click(await screen.findByText("Mark as wrong"))
        const field = screen.getByRole("textbox")
        const confirm = screen.getByRole("button", {name: "Yes, mark as wrong"}) as HTMLButtonElement
        const note = "🌍".repeat(500)
        fireEvent.change(field, {target: {value: note + "é"}})
        expect(confirm.disabled).toBe(true)
        expect(screen.getByRole("alert").textContent).toContain("500")
        fireEvent.change(field, {target: {value: note}})
        fireEvent.click(confirm)
        await screen.findByRole("status")
        expect(admin.askedFor("markDecisionWrong")).toEqual([{decisionId: "one", learn: true, note}])
    })

    it("keeps the original mark and time, including if another tab marked it first", async () => {
        const {admin} = setup()
        fireEvent.click(await screen.findByText("Mark as wrong"))
        await admin.decisions.markDecisionWrong({decisionId: "one", note: "Already marked"})
        fireEvent.click(screen.getByText("Yes, mark as wrong"))
        expect(await screen.findByText("Already marked")).toBeTruthy()
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("shows a saved mark without an action", async () => {
        setup(new WrongMark({markedAt: Timestamp.fromDate(AT), note: "Not spam"}))
        expect(await screen.findByText("Not spam")).toBeTruthy()
        expect(screen.getByRole("status").querySelector("time")?.dateTime).toBe(AT.toISOString())
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("can cancel, then retry a refusal without losing the note", async () => {
        const {admin, reload} = setup()
        fireEvent.click(await screen.findByText("Mark as wrong"))
        fireEvent.click(screen.getByText("Cancel"))
        expect(admin.askedFor("markDecisionWrong")).toHaveLength(0)
        admin.refuse("markDecisionWrong", Code.InvalidArgument)
        fireEvent.click(screen.getByText("Mark as wrong"))
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "A joke"}})
        fireEvent.click(screen.getByText("Yes, mark as wrong"))
        expect((await screen.findByRole("alert")).textContent).toContain("refused")
        expect(reload).not.toHaveBeenCalled()
        fireEvent.click(screen.getByText("Mark as wrong"))
        expect((screen.getByRole("textbox") as HTMLTextAreaElement).value).toBe("A joke")
    })
})

describe("AI decisions", () => {
    it("discovers an unknown task, follows the cursor, filters on the server and opens its decision", async () => {
        const {decisions} = new FakeAdmin()
        for (let i = 0; i < 51; i++) {
            const row = decision(String(i))
            row.facts!.excerpt = "Extrait " + i
            row.facts!.answeredAt = Timestamp.fromDate(new Date(AT.getTime() + i * 1000))
            if (!i) row.facts!.mark = new WrongMark({note: "Raison"})
            decisions.records.push(row)
        }
        const view = (opened: string) => <DecisionsView decisions={decisions} opened={opened}/>
        const {rerender} = render(view(""))
        const task = await screen.findByRole("link", {name: "nouveau/à vérifier"})
        expect(screen.getByText("51")).toBeTruthy()
        expect(screen.getByText("$0.051")).toBeTruthy()
        rerender(view(routeOf(task.getAttribute("href")!).item))
        fireEvent.click(await screen.findByText("Show more"))
        await screen.findByText("subject-0")
        expect(screen.getAllByRole("listitem")[0].textContent).toContain("subject-50")
        expect(screen.getAllByRole("listitem")[0].textContent).toContain("Extrait 50")
        fireEvent.click(screen.getByLabelText("Marked wrong only"))
        const link = (await screen.findByText("subject-0")).closest("a")!
        expect(screen.getAllByRole("listitem")).toHaveLength(1)
        rerender(view(routeOf(link.getAttribute("href")!).item))
        expect(await screen.findByText("Bonjour !")).toBeTruthy()
        expect(screen.getByText("D’accord")).toBeTruthy()
        expect(screen.getByText("Raison")).toBeTruthy()
        expect(screen.queryByRole("link", {name: "AI decision"})).toBeNull()
        expect(screen.getByText("Instructions").closest("details")?.open).toBe(false)
        expect(screen.getByText("Answer format").closest("details")?.open).toBe(false)
        expect(screen.getByText("subject-0").closest("a")).toBeNull()
    })

    it("loads each picture at its original block position and quotes the messages the model flagged", async () => {
        const admin = new FakeAdmin()
        admin.decisions.records.push(new GetDecisionResponse({
            facts: {decisionId: "chat", taskName: "chat.report", subject: "item"},
            content: [
                {kind: {case: "text", value: "The message reported: [id].\n[other] 10:20 world P1: Salut\n[id] 10:21 world REPORTED: Bonjour"}},
                {kind: {case: "picture", value: {}}},
                {kind: {case: "picture", value: {}}},
            ],
            answer: '{"offending":["id"]}',
        }))
        for (const i of [1, 2]) admin.decisions.pictures.set("chat/" + i, async () => new Picture({mediaType: "image/png"}))
        render(<DecisionsView decisions={admin.decisions} opened="chat"/>)
        await waitFor(() => expect(screen.getAllByRole("img")).toHaveLength(2))
        expect(admin.askedFor("getDecisionPicture")).toEqual([{decisionId: "chat", position: 1}, {decisionId: "chat", position: 2}])
        expect(screen.getByText("Salut")).toBeTruthy()
        expect(screen.getByText("Bonjour", {selector: "q"})).toBeTruthy()
        expect(screen.getByRole("link", {name: /Report/}).getAttribute("href")).toBe("#/reports/item")
    })

    it.each([["refusal", "Model refused"], ["max_tokens", "Answer cut short"]])("shows %s even with a stored response", async (stopReason, status) => {
        const admin = new FakeAdmin()
        const row = decision()
        row.facts!.stopReason = stopReason
        row.answer = JSON.stringify({content: [], stop_reason: stopReason})
        admin.decisions.records.push(row)
        render(<DecisionsView decisions={admin.decisions} opened="one"/>)
        expect(await screen.findByText(status)).toBeTruthy()
    })

    it("shows erasure without loading pictures or exposing the old answer", async () => {
        const admin = new FakeAdmin()
        const row = decision()
        row.facts!.erasedAt = Timestamp.fromDate(AT)
        admin.decisions.records.push(row)
        render(<DecisionsView decisions={admin.decisions} opened="one"/>)
        expect(await screen.findByText(/Erased/)).toBeTruthy()
        expect(screen.queryByText("D’accord")).toBeNull()
        expect(screen.queryByText("Bonjour !")).toBeNull()
    })
})
