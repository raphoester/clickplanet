import {Fragment, ReactNode, useEffect, useRef} from 'react'
import {BombDrop} from '../../backends/backend.ts'
import BonusIcon from '@clickplanet/ui/BonusIcon.tsx'
import CountryFlag from '../components/CountryFlag.tsx'
import {Blast, blastOf} from '@clickplanet/globe/domain/blast.ts'
import {translator} from '../../i18n/page.ts'
import {rich} from '../../i18n/rich.tsx'
import {groundsListed} from './groundsNamed.ts'
import {WaveIcon} from '@clickplanet/ui/icons.tsx'
import './BombNews.css'

const BOMB_NEWS_MS = 4000

export type BombNewsProps = {
    drop: BombDrop
    land?: string
    // A wave's: the grounds its water reached, most tiles first.
    grounds?: string[]

    onDone: () => void
}

export default function BombNews({drop, land, grounds, onDone}: BombNewsProps) {
    const done = useRef(onDone)
    useEffect(() => {
        done.current = onDone
    }, [onDone])

    useEffect(() => {
        const timer = setTimeout(() => done.current(), BOMB_NEWS_MS)
        return () => clearTimeout(timer)
    }, [drop])

    return <div className="bomb-news" role="status" aria-live="polite">
        <div className="bomb-news-line panel">
            <span className="bomb-news-art" aria-hidden="true">{drop.tile === undefined ? <WaveIcon/> : <BonusIcon kind="bomb"/>}</span>
            <CountryFlag code={drop.countryId}/>
            <span>{bombLine(blastOf({tile: drop.tile, cleared: drop.cleared.length, grounds}, land), <strong>{translator().country(drop.countryId)}</strong>)}</span>
        </div>
    </div>
}

function bombLine(blast: Blast, flag: ReactNode): ReactNode {
    switch (blast.kind) {
        case "ocean":
            return rich("news.bomb.ocean", {flag})
        case "wave":
            return rich("news.bomb.wave", {flag, grounds: grounds(blast.grounds)})
        case "land":
            return rich("news.bomb.land", {flag, land: blast.land})
        case "empty":
            return rich("news.bomb.empty", {flag})
        case "tiles":
            return rich("news.bomb.tiles", {flag, count: blast.count})
    }
}

// Every country of the line in the display face, the list's words between them in the text's.
function grounds(codes: readonly string[]): ReactNode {
    return groundsListed(codes, (name) => <strong>{name}</strong>).map((part, i) => <Fragment key={i}>{part}</Fragment>)
}
