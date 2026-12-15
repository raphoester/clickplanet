import {RefObject, useLayoutEffect, useRef} from "react"

// A countdown in a display face without equal-width digits changes width each second, and a centred box with it.
// The box keeps the widest width its line had while the line keeps its form ("Starts in 0h 00m 00s"); a new form
// ("Starts in 00s") measures again.
export function useSteadyWidth(ref: RefObject<HTMLElement | null>, line: string) {
    const widest = useRef({form: "", width: 0})

    useLayoutEffect(() => {
        const element = ref.current
        if (!element) return
        const form = line.replace(/\p{Nd}/gu, "0")
        if (form !== widest.current.form) {
            element.style.minWidth = ""
            widest.current = {form, width: 0}
        }
        const width = element.offsetWidth
        if (width > widest.current.width) {
            widest.current.width = width
            element.style.minWidth = `${width}px`
        }
    }, [ref, line])
}
