// @vitest-environment jsdom
import {cleanup, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {CaptureEffectPreview} from "./effects/index.ts"
import {renderArt} from "./renderArt.tsx"

const player = {
    displayName: "AleksandraZnadBałtyku",
    flag: <span>Poland</span>,
    earnedTitle: <span>Defender</span>,
    nameStyle: {color: "yellow"},
}

afterEach(cleanup)

describe("an item's live artwork", () => {
    it.each([
        "nameplate.solar", "nameplate.aurora", "nameplate.tidal", "frame.orbit", "frame.pl", "frame.pw", "frame.void",
        "nameplate.pl", "frame.3", "frame.season-2", "frame.demo",
    ])("shows %s once at close-up and at map size without changing the measured identity", itemId => {
        const {container, rerender} = render(renderArt({itemId, size: "showcase", player})!)
        expect(container.querySelectorAll(".cosmetic-showcase .cosmetic-illustration")).toHaveLength(1)
        expect(container.querySelector(".cosmetic-profile, .click-plate")).toBeNull()
        expect(screen.getByText(player.displayName).style.color).toBe("yellow")

        rerender(renderArt({itemId, size: "tag", player})!)
        const pill = container.querySelector(".click-plate.player-tag")!
        expect(pill.querySelectorAll(":scope > .cosmetic-trim")).toHaveLength(1)
        expect(pill.querySelector(".cosmetic-showcase, .cosmetic-profile")).toBeNull()
        expect(pill.children).toHaveLength(4)
        expect(pill.textContent).toBe("PolandDefenderAleksandraZnadBałtyku")
        expect(screen.getByText("Defender").parentElement).toBe(pill)
        const name = screen.getByText(player.displayName)
        expect(name.tagName).toBe("BDI")
        expect(name.parentElement).toBe(pill)
        expect(name.style.color).toBe("yellow")
    })

    it.each(["effect.pl", "effect.pw", "effect.void"])("passes %s and its size to the noninteractive effect preview", itemId => {
        for (const size of ["showcase", "thumbnail", "tag"] as const) {
            const art = renderArt({itemId, size, player})!
            expect(art.type).toBe(CaptureEffectPreview)
            expect(art.props).toEqual({design: itemId, size})
        }
    })

    it.each(["nameplate.tidal", "frame.pl"])("keeps a long name intact and directionally isolated on %s", itemId => {
        const {container} = render(renderArt({itemId, size: "showcase", player: {...player, displayName: "أميرةالعالمالواسعالواسع"}})!)
        expect(container.querySelector('.collection-wearer[data-length="long"] bdi')?.textContent).toBe("أميرةالعالمالواسعالواسع")
        expect(screen.getByText("Poland")).toBeTruthy()
        expect(screen.getByText("Defender")).toBeTruthy()
    })

    it("shows all four reactions, then a single sticker or flag in a small tray", () => {
        const {container, rerender} = render(renderArt({itemId: "emotes.rivals", size: "showcase", player})!)
        expect(container.querySelectorAll(".cosmetic-emote")).toHaveLength(4)
        rerender(renderArt({itemId: "emotes.pl", size: "thumbnail", player})!)
        expect(container.querySelectorAll(".cosmetic-emote")).toHaveLength(1)
        rerender(renderArt({itemId: "frame.pl", size: "thumbnail", player})!)
        expect(container.querySelector(".cosmetic-showcase .cosmetic-pl")).toBeTruthy()
        expect(container.textContent).toBe("Poland")
        rerender(renderArt({itemId: "badge.3", size: "showcase", player})!)
        expect(container.querySelector(".cosmetic-pin")).toBeTruthy()
    })
})
