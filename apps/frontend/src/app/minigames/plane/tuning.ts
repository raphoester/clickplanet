export type Rules = {
    speed: number
    turnRate: number
    bombRadius: number
    bombs: number
    reload: number
    roundSeconds: number
    loopAngle: number
    loopRecharge: number
    knockout: number
}

export type Tuning = Rules & {
    antiAir: number
    tilt: number
    across: number
    height: number
    flat: boolean
    loop: boolean
    fightCamera: boolean
}

const VIEW = {antiAir: 1, tilt: 50, across: 18, height: 2.4, flat: false, loop: true, fightCamera: true}

export function tuningOf(rules: Rules): Tuning {
    return {...rules, ...VIEW}
}
