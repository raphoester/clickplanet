import {ReactNode, useState} from "react";
import {useMoreBelow} from "./useMoreBelow.ts";
import "./ScrollArea.css"

export type ScrollAreaProps = {
    className?: string;
    children: ReactNode;
}

export default function ScrollArea(props: ScrollAreaProps) {
    const [body, setBody] = useState<HTMLDivElement | null>(null)
    const more = useMoreBelow(body)

    return <div className={more ? "scroll-area scroll-area--more" : "scroll-area"}>
        <div ref={setBody} className={props.className ? `scroll-area-body ${props.className}` : "scroll-area-body"}>
            {props.children}
        </div>
    </div>
}
