import {bindSteering} from "../steering.ts"
import type {FlagBonus} from "./types.ts"

const SHORTCUTS: Record<string, FlagBonus> = {
    Digit1: "gust", Digit2: "shield", Digit3: "fire", Numpad1: "gust", Numpad2: "shield", Numpad3: "fire",
}

export function steerOn(surface: HTMLElement, stick: HTMLElement, steer: (angle: number) => void, activate?: (kind: FlagBonus) => void) {
    return bindSteering(surface, stick, steer, {deadZone: 4, reach: 35, shortcuts: SHORTCUTS, activate})
}
