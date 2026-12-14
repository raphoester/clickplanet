import type {ReactNode} from 'react'
import {SignalLostIcon} from './icons.tsx'
import './ConnectionLost.css'

// The card shown while the server cannot be reached: the app hands it its own words.
export default function ConnectionLost({children}: {children: ReactNode}) {
    return <div className="connection-lost" role="alert">
        <div className="connection-lost-line panel">
            <span className="connection-lost-icon"><SignalLostIcon/></span>
            <span>{children}</span>
        </div>
    </div>
}
