import {CSSProperties, useId, useRef} from "react"
import {useFitSteps} from "./useFitSteps.ts"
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
    const row = useRef<HTMLDivElement>(null)
    useFitSteps(row, FIT_STEPS, FIT)

    return <div className="choices">
        <div className="choices-head">
            <span className="menu-label" id={labelId}>{label}</span>
            {note !== undefined && <span className="choices-note" id={noteId} role="alert">{note}</span>}
        </div>
        <div className="choices-options"
             ref={row}
             role="radiogroup"
             aria-labelledby={labelId}
             aria-describedby={note === undefined ? undefined : noteId}
             style={{"--choices-columns": columns} as CSSProperties}>
            {options.map((option) => <Option key={option.value}
                                             label={option.label}
                                             picked={option.value === picked}
                                             onPick={() => onPick(option.value)}/>)}
        </div>
    </div>
}

function Option({label, picked, onPick}: {label: string, picked: boolean, onPick: () => void}) {
    return <button type="button"
                   role="radio"
                   aria-checked={picked}
                   className="panel-box choice"
                   onClick={onPick}>
        {label}
    </button>
}

// A word too long for its option steps the whole row a size down, then lets it break on two lines: the options of
// one setting keep one size, and no word leaves its plate.
const FIT_STEPS = ["", "choices-options--s", "choices-options--wrap"] as const

function everyOptionFits(row: HTMLElement): boolean {
    return [...row.children].every((option) => option.scrollWidth <= option.clientWidth + 1
        && option.scrollHeight <= option.clientHeight + 1)
}

const FIT = {fits: everyOptionFits}
