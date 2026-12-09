import {type RefObject, useEffect, useRef, useState} from "react"
import Bubble, {BUBBLE_MS} from "@clickplanet/ui/Bubble.tsx"
import {newest, tell, without} from "@clickplanet/ui/told.ts"

type Told = {text: string, id: number}

// A short note over the control that caused it: ClickPlanet's bubble, for as long as ClickPlanet shows one. One at a
// time, the newest: once it is done, the one before it shows again, as on ClickPlanet's news line.
export function NoteLine({text, anchor}: {text?: string, anchor: RefObject<HTMLElement | null>}) {
    const [told, setTold] = useState<readonly Told[]>([])
    const tellings = useRef(0)

    useEffect(() => {
        if (text === undefined) return
        setTold((before) => tell(before, {text, id: ++tellings.current}, (was) => was.text === text))
    }, [text])

    const shown = newest(told)
    useEffect(() => {
        if (shown === undefined) return
        const timer = window.setTimeout(() => setTold((before) => without(before, shown)), BUBBLE_MS)
        return () => window.clearTimeout(timer)
    }, [shown])

    if (shown === undefined) return null
    return <Bubble key={shown.id} anchor={anchor}>{shown.text}</Bubble>
}
