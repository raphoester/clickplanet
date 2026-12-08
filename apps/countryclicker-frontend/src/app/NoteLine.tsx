// A short note beside the control that caused it.
export function NoteLine({text}: {text?: string}) {
    if (text === undefined) return null
    return <div className="note" role="status">{text}</div>
}
