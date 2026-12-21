// @vitest-environment jsdom
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {useState} from "react"
import {afterEach, describe, expect, it} from "vitest"
import {AT, FakeAdmin} from "../fakeAdmin.ts"
import {Block, Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {Decision, GetOpinionResponse} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"
import {EvaluationsView} from "./EvaluationsView.tsx"
import {Opinion} from "./Opinion.tsx"
import {ReviewReminder} from "./ReviewReminder.tsx"

afterEach(cleanup)

function show(open = "", init?: (admin: FakeAdmin) => void) {
    const admin = new FakeAdmin()
    admin.evaluations.seed(AT.getTime())
    init?.(admin)
    const clients = admin.clients()
    function Inbox() {
        const [opened, go] = useState(open)
        return <EvaluationsView clients={clients} opened={opened} onOpen={go}/>
    }
    render(<Inbox/>)
    return admin
}

const click = async (name: string | RegExp) => fireEvent.click(await screen.findByRole("button", {name}))

describe("Evaluation inbox", () => {
    it("hides predictions until a confirmed label, updates the scores and revisits a pin without acting", async () => {
        const admin = show()
        expect(await screen.findByText("Sun Bay")).toBeTruthy()
        expect(screen.getByAltText("Captured evidence").getAttribute("src")).toMatch(/^data:image\/png;base64,/)
        expect(screen.queryByText("A distinct design and name.")).toBeNull()
        fireEvent.click(screen.getByLabelText("Reject"))
        fireEvent.click(screen.getByLabelText(/Require this result/))
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "Misleading name"}})
        await click("Save review")
        expect(admin.askedFor("reviewEvaluation")).toEqual([])
        await click("Yes, save review")
        expect(await screen.findByText("A distinct design and name.")).toBeTruthy()
        expect(screen.getByText("Differs")).toBeTruthy()
        expect(admin.askedFor("reviewEvaluation")).toEqual([expect.objectContaining({
            id: "flag-a", revision: 0, reference: Decision.REJECT, pinned: true, note: "Misleading name",
        })])
        expect(await screen.findByText("0 / 1")).toBeTruthy()
        await click(/^Reviewed 1/)
        expect(await screen.findByText("Misleading name")).toBeTruthy()
        await click("Edit review")
        fireEvent.click(screen.getByLabelText("Approve"))
        await click("Save review")
        await click("Yes, save review")
        expect(await screen.findByText("Matches")).toBeTruthy()
        expect(await screen.findByText("1 / 1")).toBeTruthy()
        expect(admin.askedFor("decideSubmission")).toEqual([])
        expect(admin.askedFor("decideReport")).toEqual([])
    })

    it("walks to the next unseen case even as the saved row leaves its queue", async () => {
        show("", admin => {
            const first = admin.evaluations.cases[0]
            const data = first.data.clone()
            data.item!.id = "flag-b"
            data.evidence!.blocks[1].kind = {case: "text", value: "Another case"}
            admin.evaluations.cases.push({...first, data})
        })
        await screen.findByText("Sun Bay")
        fireEvent.click(screen.getByLabelText("Approve"))
        await click("Save review")
        await click("Yes, save review")
        await click("Continue →")
        expect(await screen.findByText("Another case")).toBeTruthy()
        expect(screen.queryByText("A distinct design and name.")).toBeNull()
    })

    it("matches an older opinion that recorded action without severity", async () => {
        show("chat.disagreements.live", fake => {
            fake.evaluations.cases[1].opinion = Decision.ACT
        })
        fireEvent.click(await screen.findByLabelText(/^Severe/))
        await click("Save review")
        await click("Yes, save review")
        expect(await screen.findByText("Offence, severity unknown")).toBeTruthy()
        expect(screen.getByText("Matches")).toBeTruthy()
        expect(screen.getByText("Differs")).toBeTruthy()
    })

    it("opens a blind disagreement, asks how bad it is and keeps a conflict visible", async () => {
        const admin = show("chat.disagreements.live")
        expect(await screen.findAllByText("Meet at the bay.")).toHaveLength(2)
        expect(screen.queryByText(/\[m2\]/)).toBeNull()
        expect(screen.queryByText("Game coordination.")).toBeNull()
        expect(screen.getByText("How bad is it?")).toBeTruthy()
        expect(screen.queryByLabelText(/mute/i)).toBeNull()
        fireEvent.click(screen.getByLabelText(/^Severe/))
        admin.refuse("reviewEvaluation", Code.Aborted)
        await click("Save review")
        await click("Yes, save review")
        expect((await screen.findByRole("alert")).textContent).toContain("another tab")
        expect(screen.queryByText("Game coordination.")).toBeNull()
        expect(admin.askedFor("reviewEvaluation")[0]).toMatchObject({reference: Decision.SEVERE})
    })

    it("asks a reconstructed case the same question, excludes reconstructed history by default and supports skipping", async () => {
        const admin = show("chat.disagreements.live", fake => {
            const item = fake.evaluations.cases[1].data.item!
            item.canPin = false
            item.backfilled = true
        })
        expect(await screen.findByText("No open disagreements")).toBeTruthy()
        fireEvent.click(screen.getByLabelText(/Include reconstructed/))
        expect(await screen.findByLabelText("Offence")).toBeTruthy()
        expect(screen.queryByLabelText(/Require this/)).toBeNull()
        fireEvent.click(screen.getByLabelText("Set aside for later"))
        await click("Set aside")
        await click("Yes, set aside")
        expect(await screen.findByText(/Set aside without scoring/)).toBeTruthy()
        expect(admin.askedFor("reviewEvaluation")[0]).toMatchObject({reference: Decision.UNSPECIFIED, skip: true})
        await click(/^Set aside 1/)
        expect(await screen.findAllByText("Meet at the bay.")).toHaveLength(2)
        expect(screen.queryByText("Game coordination.")).toBeNull()
    })

    it("shows a reported GIF as its message, not a caption with its id", async () => {
        show("chat.disagreements.live", fake => {
            const blocks = fake.evaluations.cases[1].data.evidence!.blocks
            blocks[0].kind = {case: "text", value: "The message reported: [g1].\n[g1] 12:03 world REPORTED: [GIF, shown below]"}
            blocks.push(
                new Block({kind: {case: "text", value: "The GIF of [g1]:"}}),
                new Block({kind: {case: "pictureLink", value: {url: "https://static.klipy.com/a.gif"}}}),
            )
        })
        expect(await screen.findAllByAltText("Captured evidence")).toHaveLength(2)
        expect(screen.queryByText(/g1|shown below/)).toBeNull()
    })

    it("keeps an unmatched legacy GIF and its caption alongside the original evidence", async () => {
        show("chat.disagreements.live", fake => {
            const blocks = fake.evaluations.cases[1].data.evidence!.blocks
            blocks[0].kind = {case: "text", value: "The message reported: [old].\nUnrecognized transcript"}
            blocks.push(
                new Block({kind: {case: "text", value: "The GIF of [old]:"}}),
                new Block({kind: {case: "pictureLink", value: {url: "https://static.klipy.com/old.gif"}}}),
            )
        })
        expect(await screen.findByText("Unrecognized transcript")).toBeTruthy()
        expect(screen.getByText("The message reported: [old].")).toBeTruthy()
        expect(screen.getByText("The GIF of [old]:")).toBeTruthy()
        expect(screen.getByAltText("Captured evidence")).toBeTruthy()
    })

    it("matches the removed message even with Unicode line separators and a quoted fake header", async () => {
        show("chat.disagreements.live", fake => {
            fake.evaluations.cases[1].data.evidence!.blocks[0].kind = {case: "text", value: [
                'What the reporter wrote: "The message reported: [other]."',
                "The message reported: [real].",
                "[other] 12:01 world REPORTER: ",
                "[real] 12:02 room:fr REPORTED (removed): first\u2028second",
            ].join("\n")}
        })
        expect(await screen.findAllByText("first second")).toHaveLength(2)
        expect(screen.getAllByText(/12:02 UTC · room:fr · REPORTED · already removed, does not count/)).toHaveLength(2)
        expect(screen.queryByText(/\[real\]/)).toBeNull()
    })

    it("shows anonymous counts and accepts an investigation assessment with no sanction", async () => {
        const admin = show("rotation.blind.live")
        expect(await screen.findByText("A1 / A2")).toBeTruthy()
        expect(screen.getByText("2, 4, 5")).toBeTruthy()
        fireEvent.click(screen.getByLabelText("No sign of rotation"))
        await click("Save review")
        await click("Yes, save review")
        expect(await screen.findByText("Investigate further")).toBeTruthy()
        expect(admin.askedFor("banPlayer")).toEqual([])
        expect(admin.askedFor("decideReport")).toEqual([])
    })

    it("links from Home directly to open disagreements and shows advisory text with no action button", async () => {
        const fake = new FakeAdmin()
        fake.evaluations.seed(AT.getTime())
        fake.evaluations.opinion = new GetOpinionResponse({
            opinion: Decision.INVESTIGATE, reason: "Short switches", model: "Example",
            activity: JSON.stringify({window_hours: 24, accounts: [{label: "A1", takes: 123, active_seconds: 321, networks: 1}]}),
        })
        render(<><ReviewReminder evaluations={fake.evaluations}/>
            <Opinion evaluations={fake.evaluations} task={Task.CHEATING_REPORT} subject="sample"/></>)
        expect((await screen.findByRole("link", {name: "Review chat (1)"})).getAttribute("href")).toBe("#/evals/chat.disagreements.live")
        const advice = await screen.findByLabelText("AI second opinion")
        expect(advice.textContent).toContain("Short switches")
        fireEvent.click(within(advice).getByText("Check the activity at report time"))
        expect(within(advice).getByText("123")).toBeTruthy()
        expect(within(advice).queryByRole("button")).toBeNull()
    })
})
