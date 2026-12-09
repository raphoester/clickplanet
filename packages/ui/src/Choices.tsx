import {CSSProperties, useId} from "react"
import "./Choices.css"

export type Choice<Value extends string> = {value: Value, label: string}

export type ChoicesProps<Value extends string> = {
    label: string
    options: readonly Choice<Value>[]
    picked?: Value
    onPick: (value: Value) => void
    // Why a pick did not stay, said in the label's line: it moves no option and covers none.
    note?: string
}

// Up to three in a row; four go in two rows of two.
const MOST_IN_A_ROW = 3

export default function Choices<Value extends string>({label, options, picked, onPick, note}: ChoicesProps<Value>) {
    const labelId = useId()
    const noteId = useId()
    const columns = options.length <= MOST_IN_A_ROW ? options.length : 2

    return <div className="choices">
        <div className="choices-head">
            <span className="menu-label" id={labelId}>{label}</span>
            {note !== undefined && <span className="choices-note" id={noteId} role="alert">{note}</span>}
        </div>
        <div className="choices-options"
             role="radiogroup"
             aria-labelledby={labelId}
             aria-describedby={note === undefined ? undefined : noteId}
             style={{"--choices-columns": columns} as CSSProperties}>
            {options.map((option) => <button key={option.value}
                                             type="button"
                                             role="radio"
                                             aria-checked={option.value === picked}
                                             className="panel-box choice"
                                             onClick={() => onPick(option.value)}>
                {option.label}
            </button>)}
        </div>
    </div>
}
