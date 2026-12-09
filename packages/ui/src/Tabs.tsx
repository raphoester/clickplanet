import type {ReactNode} from "react"
import "./Tabs.css"

export type Tab<Value extends string> = {value: Value, label: string}

export type TabsProps<Value extends string> = {
    // The name of the row of tabs, read aloud.
    label: string
    // From useId: the tabs and their panel name each other with it.
    id: string
    tabs: readonly Tab<Value>[]
    picked: Value
    onPick: (value: Value) => void
}

// The panel under the tabs, named by the tab picked.
export function TabPanel({id, picked, className, children}: {id: string, picked: string, className?: string, children: ReactNode}) {
    return <div role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${picked}`} className={className}>{children}</div>
}

export default function Tabs<Value extends string>({label, id, tabs, picked, onPick}: TabsProps<Value>) {
    return <div className="tabs" role="tablist" aria-label={label}>
        {tabs.map((tab) => <button key={tab.value}
                                   type="button"
                                   role="tab"
                                   id={`${id}-${tab.value}`}
                                   aria-selected={picked === tab.value}
                                   aria-controls={`${id}-panel`}
                                   className={`button button-mini tab${picked === tab.value ? " button-secondary" : ""}`}
                                   onClick={() => onPick(tab.value)}>
            {tab.label}
        </button>)}
    </div>
}
