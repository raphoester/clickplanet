// @vitest-environment jsdom
import {cleanup, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {renderArt} from "./renderArt.tsx"

const player = {
    displayName: "AleksandraZnadBałtyku",
    flag: <span>Poland</span>,
    earnedTitle: <span>Defender</span>,
    nameStyle: {color: "yellow"},
}

afterEach(cleanup)

describe("an item's live artwork", () => {
    it("uses the map pill's geometry, identity order, and actual name colour", () => {
        const {container} = render(renderArt({itemId: "nameplate.solar", size: "tag", player})!)
        const pill = container.querySelector(".click-plate.player-tag")!
        expect(pill.textContent).toBe("PolandDefenderAleksandraZnadBałtyku")
        expect(screen.getByText("Defender").parentElement).toBe(pill)
        const name = screen.getByText(player.displayName)
        expect(name.tagName).toBe("BDI")
        expect(name.parentElement).toBe(pill)
        expect(name.style.color).toBe("yellow")
    })

    it.each(["nameplate.pl", "frame.pl"])("keeps a long name intact and directionally isolated on %s", itemId => {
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
        rerender(renderArt({itemId: "nameplate.pl", size: "thumbnail", player})!)
        expect(container.textContent).toBe("Poland")
        rerender(renderArt({itemId: "badge.3", size: "showcase", player})!)
        expect(container.querySelector(".cosmetic-pin")).toBeTruthy()
    })
})
