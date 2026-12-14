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

// A button's words take more than one line: its text is taller than one and a half lines of its type.
export function buttonsWrap(row: HTMLElement): boolean {
    return [...row.querySelectorAll<HTMLElement>(".button")].some((button) => {
        const range = document.createRange()
        range.selectNodeContents(button)
        return range.getBoundingClientRect().height > 1.5 * parseFloat(getComputedStyle(button).fontSize)
    })
}
