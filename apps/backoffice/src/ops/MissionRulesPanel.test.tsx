// @vitest-environment jsdom
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {SaveRulesRequest} from "../gen/grpc/flagmissions/v1/admin_pb.ts"
import {MissionRulesPanel} from "./MissionRulesPanel.tsx"

afterEach(cleanup)

const type = (label: string, value: string) =>
    fireEvent.change(screen.getByLabelText(label), {target: {value}})

const saveButton = () => screen.getByRole("button", {name: "Save"}) as HTMLButtonElement

describe("the mission rules page", () => {
    it("lists the player missions' rule sets, what each plays and the one playing", async () => {
        render(<MissionRulesPanel missions={new FakeAdmin().missions} flagMissions={new FakeAdmin().flagMissions}/>)

        expect(await screen.findByText("5 a day, 3 open")).toBeTruthy()
        expect(screen.getByRole("heading", {name: "Player missions"})).toBeTruthy()
    })

    it("shows the numbers a flag's mission is drawn with", async () => {
        render(<MissionRulesPanel missions={new FakeAdmin().missions} flagMissions={new FakeAdmin().flagMissions}/>)

        expect(await screen.findByLabelText("Goal, % of what the flag did to other flags the day before")).toHaveProperty("value", "30")
        expect(screen.getByLabelText("Least goal, tiles or shields")).toHaveProperty("value", "250")
        expect(screen.getByLabelText("Most goal, tiles or shields")).toHaveProperty("value", "5000")
        expect(screen.getByLabelText("Points for a flag with no season points")).toHaveProperty("value", "10")
        expect(screen.getByLabelText("Points for the season's leader")).toHaveProperty("value", "3")
        expect(saveButton().disabled).toBe(true)
    })

    it("asks first, says what changes, then saves every number", async () => {
        const admin = new FakeAdmin()
        render(<MissionRulesPanel missions={admin.missions} flagMissions={admin.flagMissions}/>)
        await screen.findByLabelText("Least goal, tiles or shields")

        type("Least goal, tiles or shields", "300")
        type("Most goal, tiles or shields", "4000")
        fireEvent.click(saveButton())

        expect(screen.getByRole("list", {name: "What changes"}).textContent).toContain("Least goal, tiles or shields 250 → 300")
        expect(screen.getByRole("list", {name: "What changes"}).textContent).toContain("Most goal, tiles or shields 5000 → 4000")
        expect(admin.askedFor("saveMissionRules")).toEqual([])
        fireEvent.click(screen.getByRole("button", {name: "Yes, save"}))

        expect(await screen.findByRole("status")).toHaveProperty("textContent", "Saved.")
        const [saved] = admin.askedFor("saveMissionRules") as SaveRulesRequest[]
        expect(saved.rules?.toJson()).toEqual({goalPercent: 30, leastGoal: 300, mostGoal: 4000, fewestPoints: 3, mostPoints: 10})
        await waitFor(() => expect(screen.getByText("No change yet")).toBeTruthy())
        expect(screen.getByRole("status").textContent).toBe("Saved.")
        expect(admin.askedFor("getMissionRules")).toHaveLength(1)
    })

    it("keeps a number that is not whole from the server", async () => {
        render(<MissionRulesPanel missions={new FakeAdmin().missions} flagMissions={new FakeAdmin().flagMissions}/>)
        await screen.findByLabelText("Points for the season's leader")

        type("Points for the season's leader", "")

        expect(screen.getByRole("alert").textContent).toBe("Points for the season's leader: a whole number.")
        expect(saveButton().disabled).toBe(true)
    })

    it("quotes the server when it refuses the numbers", async () => {
        const admin = new FakeAdmin()
        admin.refuse("saveMissionRules", Code.InvalidArgument)
        render(<MissionRulesPanel missions={admin.missions} flagMissions={admin.flagMissions}/>)
        await screen.findByLabelText("Points for the season's leader")

        type("Points for the season's leader", "11")
        fireEvent.click(saveButton())
        fireEvent.click(screen.getByRole("button", {name: "Yes, save"}))

        expect((await screen.findByRole("alert")).textContent).toContain("The server refused it")
    })
})
