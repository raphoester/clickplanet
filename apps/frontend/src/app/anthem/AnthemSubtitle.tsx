import {ReactNode} from "react"
import {AnthemCredit} from "./anthemsAsset.ts"
import "./AnthemSubtitle.css"

type Props = {text: string, credit?: AnthemCredit} | {text?: never, credit: AnthemCredit}

// The credit's parts wrap whole, and the separator goes with the line break: no line starts or ends with it.
export default function AnthemSubtitle({text, credit}: Props) {
    const parts: ReactNode[] = text?.split(" · ") ?? []
    if (credit) {
        parts.push(<a href={credit.source} target="_blank" rel="noopener noreferrer">{credit.artist}</a>,
            <a href={credit.licenseUrl} target="_blank" rel="license noopener noreferrer">{credit.license}</a>)
    }
    if (parts.length === 1) return <span className="anthem-subtitle">{text}</span>
    return <span className="anthem-subtitle anthem-subtitle--parts">
        <span className="anthem-parts">
            {parts.map((part, i) => <span key={i} className="anthem-part">{part}</span>)}
        </span>
    </span>
}
