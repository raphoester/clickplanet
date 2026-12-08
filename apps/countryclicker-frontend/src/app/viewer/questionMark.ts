export const QUESTION_MARK = {
    size: 100,
    hook: "M 31 37 C 31 14, 69 14, 69 36 C 69 52, 50 51, 50 65",
    strokeWidth: 17,
    dot: {cx: 50, cy: 85, r: 9},
} as const

export function drawQuestionMark(
    context: CanvasRenderingContext2D,
    x: number,
    y: number,
    size: number,
    ink: string,
    shadow: string,
): void {
    const hook = new Path2D(QUESTION_MARK.hook)
    const {cx, cy, r} = QUESTION_MARK.dot

    const pass = (colour: string, offsetX: number, offsetY: number) => {
        context.save()
        context.translate(x + offsetX, y + offsetY)
        context.scale(size / QUESTION_MARK.size, size / QUESTION_MARK.size)

        context.strokeStyle = colour
        context.lineWidth = QUESTION_MARK.strokeWidth
        context.lineCap = "round"
        context.lineJoin = "round"
        context.stroke(hook)

        context.fillStyle = colour
        context.beginPath()
        context.arc(cx, cy, r, 0, 2 * Math.PI)
        context.fill()

        context.restore()
    }

    pass(shadow, -size * 0.03, size * 0.04)
    pass(ink, 0, 0)
}
