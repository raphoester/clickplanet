// @vitest-environment jsdom
import {cleanup, render, screen, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {afterEach, describe, expect, it} from "vitest"
import {renderArt} from "../renderArt.tsx"
import {DisplayCase} from "./DisplayCase.tsx"

const player = {displayName: "MoonlitVoyager", flag: <span>Poland</span>, earnedTitle: <span>Settler</span>}
const props = {player, renderArt, label: "Preview", celebrate: false, children: null}

afterEach(cleanup)

describe("the display case", () => {
    it("previews only the plate in the selected frame's offer and leaves solo frames and inventory alone", () => {
        const frame = {...props, itemId: "frame.pl"}
        const {container, rerender} = render(<DisplayCase {...frame} productId="pack.pl"
                                                        itemIds={["frame.pl", "nameplate.tidal"]}/>)
        expect(container.querySelector(".cosmetic-profile .cosmetic-illustration.cosmetic-tidal")).toBeTruthy()
        expect(screen.getAllByText(player.displayName)).toHaveLength(1)
        rerender(<DisplayCase {...frame} productId="pack.pl" itemIds={["frame.pl", "emotes.pl"]}/>)
        expect(container.querySelector(".cosmetic-showcase")).toBeNull()
        expect(container.querySelector(".cosmetic-profile bdi")?.textContent).toBe(player.displayName)
        rerender(<DisplayCase {...frame}/>)
        expect(container.querySelector(".cosmetic-showcase")).toBeNull()
    })

    it.each(["emotes.pl", "emotes.rivals"])("previews each %s reaction at both sizes without sending", async itemId => {
        const user = userEvent.setup()
        render(<DisplayCase {...props} itemId={itemId}/>)
        const preview = screen.getByRole("img")
        const group = screen.getByRole("group", {name: "Preview"})
        const buttons = within(group).getAllByRole("button")
        expect(buttons).toHaveLength(4)
        expect(within(preview).getByText(player.displayName)).toBeDefined()
        expect(preview.querySelector(".chat-message-text .cosmetic-emote")?.getAttribute("width")).toBe("3em")
        const poses = () => [...preview.querySelectorAll(".cosmetic-emote > g")].map(g => g.getAttribute("transform"))
        const initial = poses()
        buttons[1].focus()
        await user.keyboard("{Enter}")
        expect(buttons[0].getAttribute("aria-pressed")).toBe("false")
        expect(buttons[1].getAttribute("aria-pressed")).toBe("true")
        const selected = buttons[1].querySelector(".cosmetic-emote > g")?.getAttribute("transform")
        expect(poses()).toEqual([selected, selected])
        expect(poses()).not.toEqual(initial)
        expect(screen.getAllByRole("button")).toHaveLength(4)
    })
})
