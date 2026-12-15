import type {ScreenBox} from "./stakeArrows.ts"
import type {ViewSize} from "./bonusPointer.ts"

// What the page draws over the globe, from the edges it publishes on its root (useEdge): the panel on the left (Menu's
// MENU_RIGHT, a sideways Sheet's SHEET_RIGHT), the status bar (StatusBar's STATUS_BOTTOM) and the dock (ClickBudgetMeter's
// DOCK_DRAWN_HEIGHT). Each is none when it is not drawn.
const LEFT_PANELS = ["--menu-right", "--sheet-right"] as const
const STATUS_BOTTOM = "--status-bottom"
const DOCK_HEIGHT = "--dock-drawn-height"

// The dock floats this far over the screen's bottom (ClickBudgetMeter.css).
const DOCK_GAP = 16

// The part of the canvas, in CSS pixels, that no panel or bar covers. cover: the share of its height a sheet covers at
// the bottom.
export function screenRoomOf(size: ViewSize, cover: number): ScreenBox {
    const root = document.documentElement.style
    const edge = (property: string) => parseFloat(root.getPropertyValue(property)) || 0
    const dock = edge(DOCK_HEIGHT)
    return {
        left: Math.max(...LEFT_PANELS.map(edge)),
        top: edge(STATUS_BOTTOM),
        right: size.width,
        bottom: Math.min(size.height * (1 - cover), size.height - (dock > 0 ? dock + DOCK_GAP : 0)),
    }
}
