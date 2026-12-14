// The title is one size, a step smaller when its words take more than two lines or a word is wider than the screen.
export function titleOverflows(head: HTMLElement): boolean {
    const style = getComputedStyle(head)
    const size = parseFloat(style.fontSize)
    if (!size) return false
    const text = head.clientHeight - parseFloat(style.paddingTop || "0") - parseFloat(style.paddingBottom || "0")
    return Math.round(text / size) > 2 || head.scrollWidth > head.clientWidth + 1
}

// Every button of the row is one size, a step smaller when one of their words does not fit.
export function buttonsOverflow(row: HTMLElement): boolean {
    return [...row.querySelectorAll<HTMLElement>(".button")].some((button) => button.scrollWidth > button.clientWidth + 1)
}
