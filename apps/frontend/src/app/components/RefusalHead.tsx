import {ReactNode} from "react"
import "./RefusalHead.css"

// The head of a dialog that says why a click was refused: a drawn icon in its plate, then the line.
export default function RefusalHead({icon, children}: {icon: ReactNode, children: ReactNode}) {
    return <h3 className="refusal-head">
        <span className="refusal-head-icon" aria-hidden="true">{icon}</span>
        <span>{children}</span>
    </h3>
}
