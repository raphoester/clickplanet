import {CSSProperties, ReactNode} from "react"
import "./StatTiles.css"

// Two tiles a row, or `columns`.
export function StatTiles({children, columns}: {children: ReactNode, columns?: number}) {
    return <dl className="stat-tiles"
               style={columns === undefined ? undefined : {"--stat-columns": columns} as CSSProperties}>{children}</dl>
}

export function StatTile({label, value}: {label: string, value: ReactNode}) {
    return <div className="panel-box stat-tile">
        <dt>{label}</dt>
        <dd>{value}</dd>
    </div>
}
