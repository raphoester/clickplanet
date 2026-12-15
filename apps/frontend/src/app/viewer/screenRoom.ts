import type {ScreenBox} from "./stakeArrows.ts"
import type {ViewSize} from "./bonusPointer.ts"

const LEFT_PANELS = ["--menu-right", "--sheet-right"] as const
const STATUS_BOTTOM = "--status-bottom"
const DOCK_HEIGHT = "--dock-drawn-height"

// Must match ClickBudgetMeter.css.
const DOCK_GAP = 16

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
