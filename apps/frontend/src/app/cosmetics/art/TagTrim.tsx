// The same silhouettes as Plumage and the showcase crests, redrawn for a 44px tag. Broad facets replace
// subpixel filigree. Static paths keep each map tag independent of SVG IDs and paint servers.
const coral = "M18 25Q9 20 9 10L11 5M10 15L4 11 3 8M9 12L15 10 16 7M14 22L5 19 4 17"

const sides = {
    tendrils: <>
        <path d="M24 13C20 7 11 13 12 3Q8 7 11 12C3 9 6 5 7 4C-1 6 4 16 11 17
                 C5 12 0 17 2 22C3 18 6 19 8 23Q12 28 20 22
                 C11 32 6 26 6 25Q3 33 14 32Q8 34 8 38Q19 37 23 29Z"
              fill="var(--art-deep)" stroke="var(--art-rim)" strokeWidth="1.3"/>
        <path d="M4 10Q7 14 16 15Q8 17 4 10ZM4 17Q7 15 11 19L16 18Q12 22 9 19ZM9 30Q16 30 18 26Q16 32 9 30Z"
              fill="var(--art-flash)"/>
        <circle cx="4" cy="36" r="1.5" fill="var(--art-rim)"/>
    </>,
    sunwing: <>
        <path d="M23 13Q10 10 1.5 3.5Q2 10 8 15L3 13Q5 20 12 23L7 22Q10 29 18 30L15 34L24 31Z"
              fill="var(--gold)" stroke="var(--ink)" strokeWidth="1.8"/>
        <path d="M4 7Q11 12 22 14L19 18Q8 16 4 7ZM6 16Q12 19 20 20L19 23Q10 22 6 16Z"
              fill="var(--cream)" stroke="var(--gold-ink)" strokeWidth=".8"/>
        <path d="M10 24 21 25 21 29Q15 29 10 24Z" fill="var(--art-stone)"/>
        <path d="M7 10 19 14 14 14ZM10 18 18 20 14 20ZM12 25 18 26 15 27Z" fill="var(--text)"/>
        <path d="M9 29 10 32 13 33 10 34 9 37 8 34 5 33 8 32Z" fill="var(--gold-light)" stroke="var(--ink)"/>
    </>,
    ice: <>
        <path d="M23 14 19 7 17 12 11 3 10 15 1.5 10 6 22 2 26 10 27 7 36 16 32 19 37 24 30Z"
              fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.8"/>
        <path d="M11 6 18 16 12 22 4 13 10 17ZM4 25 8 22 13 26 9 34 12 26Z" fill="var(--freeze-light)"/>
        <path d="M12 9 13 21 17 16ZM4 14 13 22 8 21ZM9 34 13 26 21 22ZM17 32 21 29 19 35Z" fill="var(--art-deep)"/>
        <path d="M13 21 20 18 21 23 13 26 8 22ZM11 16V10L13 21Z" fill="var(--art-flash)"/>
        <path d="M6 4 8 8 6 10 4 7ZM3 29 5 31 4 34 2 32Z" fill="var(--text)" stroke="var(--ink)"/>
    </>,
    wave: <>
        <path d="M23 13C16 12 16 6 9 7Q3 7 1 15L4 14C2 18 6 22 9 18Q6 17 8 15C14 12 16 26 2 24
                 Q3 30 11 31L8 33Q17 36 24 30Z" fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.8"/>
        <path d="M2 14Q6 3 16 11L21 15 16 14Q14 16 13 14Q15 17 13 20C13 13 7 11 6 17Q4 16 6 12Z"
              fill="var(--text)"/>
        <path d="M4 26Q15 28 16 18L18 23Q11 31 4 26ZM11 33Q19 30 21 25L22 30Z" fill="var(--art-deep)"/>
        <path d="M4 25Q13 26 15 20Q13 29 4 25ZM11 31Q15 30 17 27Q16 31 11 31Z" fill="var(--art-flash)"/>
        <path d="M3 19Q7 22 4 23Q2 23 3 19ZM15 4Q20 5 18 8Q15 8 15 4Z" fill="var(--freeze-light)" stroke="var(--ink)"/>
    </>,
    reef: <>
        <g fill="none" strokeLinecap="round">
            <path d={coral} stroke="var(--ink)" strokeWidth="5"/>
            <path d={coral} stroke="var(--gold)" strokeWidth="2.5"/>
        </g>
        <path d="M22 18Q16 18 12 22Q7 25 1 23Q3 28 9 29L6 31Q13 35 23 30Z"
              fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.8"/>
        <path d="M4 25Q9 26 15 22Q9 29 4 25Z" fill="var(--text)"/>
        <path d="M9 31Q14 29 18 24L19 30Z" fill="var(--art-deep)"/>
        <path d="M6 4 7 6 6 8 5 6ZM12 33 14 36 12 39 10 36Z" fill="var(--art-lit)" stroke="var(--ink)"/>
    </>,
    feathers: <>
        <path d="M23 13Q14 5 4 4Q5 9 10 13L1.5 10Q3 17 10 21L5 20Q8 27 16 29L11 32Q17 35 24 30Z"
              fill="var(--gold)" stroke="var(--ink)" strokeWidth="1.8"/>
        <path d="M6 6Q14 8 22 15L20 18Q12 15 6 6ZM4 13Q14 16 20 20L19 23Q10 21 4 13Z"
              fill="var(--text)" stroke="var(--ink)" strokeWidth=".8"/>
        <path d="M7 7 18 13 15 13ZM6 15 15 19 12 19Z" fill="var(--text-muted)"/>
        <path d="M8 22 21 25 22 30 14 32 19 28Q13 28 8 22Z" fill="var(--art-stone)"/>
        <path d="M5 28 8 31 6 34 3 31Z" fill="var(--art-stone)" stroke="var(--ink)"/>
    </>,
    orbit: <>
        <path d="M5 14Q13 8 24 13L23 31Q15 35 6 32L19 27 18 17Z" fill="var(--art-rim)" stroke="var(--ink)" strokeWidth="1.6"/>
        <circle cx="10.5" cy="21.5" r="8" fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.8"/>
        <path d="M4 20 7 15 11 15 9 18 10 20 7 24ZM12 19 14 16 17 20 14 23Z" fill="var(--cream)"/>
        <path d="M5 25Q13 27 17 20Q16 32 5 25Z" fill="var(--art-deep)"/>
        <path d="M3.5 22C-4 33 23 19 18 17" fill="none" stroke="var(--ink)" strokeWidth="3.6" strokeLinecap="round"/>
        <path d="M3.5 22C-4 33 23 19 18 17" fill="none" stroke="var(--art-rim)" strokeWidth="1.7" strokeLinecap="round"/>
        <path d="M5 5 6 8 9 9 6 10 5 13 4 10 1 9 4 8ZM11 33 14 36 11 39 8 36Z" fill="var(--art-lit)" stroke="var(--ink)"/>
    </>,
    mail: <>
        <path d="M1 12 13 6 24 18 21 31 8 33 4 26Z" fill="var(--gold)" stroke="var(--ink)" strokeWidth="1.8"/>
        <path d="M3 13 13 8 20 17 10 18Z" fill="var(--art-stone)" stroke="var(--ink)"/>
        <path d="M1 12 15 17 23 16 21 29 8 30 4 26Z" fill="var(--cream)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M4 26 11 21 21 27 8 30Z" fill="var(--art-stone)" stroke="var(--ink)"/>
        <path d="M2 13 11 21 20 23" fill="none" stroke="var(--ink)"/>
        <path d="M4 14 7 15 10 18 7 17ZM10 16 13 17 16 20 13 19Z" fill="var(--art-stone)"/>
    </>,
}

// The right end is mirrored by the host. The comet's tail flies away from the name.
const comet = <>
    <path d="M3 30 21 26 21 31 9 35 12 31Z" fill="var(--art-rim)" stroke="var(--ink)" strokeWidth="1.5"/>
    <path d="M1.5 5 16 16 15 11 22 22 14 31 4 23 1 15 6 18Z" fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.8"/>
    <path d="M4 10 16 21 11 21ZM4 18 13 25 7 24Z" fill="var(--art-flash)"/>
    <path d="M9 21 17 19 18 26 12 30Z" fill="var(--art-rim)" stroke="var(--ink)" strokeWidth="1.5"/>
    <path d="M11 22 16 21 14 26Z" fill="var(--text)"/>
    <path d="M4 29 6 33 4 36 2 33ZM11 4 13 7 11 10 9 7Z" fill="var(--art-lit)" stroke="var(--ink)"/>
</>

const crests = {
    heart: <>
        <path d="M3 8Q8 5 14 6L10 3Q16 6 19 4Q19 1 17 1Q21 0 22 3Q26-1 29 2L26 4Q31 6 34 3L31 6Q38 5 41 8
                 Q28 6 23 11Q16 6 3 8Z" fill="var(--ink)" stroke="var(--art-rim)" strokeWidth="1.3"/>
        <path d="M18 6Q20 3 23 5L22 7L24 9L20 6ZM25 4Q28 4 25 8Z" fill="var(--art-lit)"/>
    </>,
    sunrise: <>
        <path d="M2 8 11 6 7 3 17 5 16 1 22 4 28 1 27 5 37 3 33 6 42 8Z" fill="var(--gold)" stroke="var(--ink)" strokeWidth="1.6"/>
        <path d="M11 8 19 6H25L33 8Z" fill="var(--art-stone)"/>
        <path d="M22 1 27 6 22 11 17 6Z" fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M22 2 19 6H22Z" fill="var(--cream)"/>
    </>,
    north: <>
        <path d="M2 8 10 3 14 6 16 2 18 5 22 1 26 5 28 2 30 6 34 3 42 8Z"
              fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M5 8 10 4 12 8ZM16 4 19 8H16ZM28 3 26 8H29ZM34 4 39 8H32Z" fill="var(--text)"/>
        <path d="M22 1 26 6 22 11 18 6Z" fill="var(--art-deep)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M22 2 25 6H19L22 10Z" fill="var(--freeze)"/>
    </>,
    shell: <>
        <path d="M3 8Q4 4 8 6L11 8Q12 2 17 4Q18 0 22 2Q26 0 27 4Q32 2 33 8L36 6Q40 4 41 8Z"
              fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M12 8 13 5 19 8 17 4 21 7 22 2 23 7 27 4 25 8 31 5 32 8Z" fill="var(--art-flash)"/>
        <circle cx="22" cy="8" r="3" fill="var(--cream)" stroke="var(--ink)" strokeWidth="1.2"/>
    </>,
    lagoon: <>
        <path d="M2 8Q6 5 12 6Q22-1 32 6Q38 5 42 8Z" fill="var(--art-deep)" stroke="var(--ink)" strokeWidth="1.5"/>
        <circle cx="19" cy="5.4" r="4.6" fill="var(--gold)" stroke="var(--ink)" strokeWidth="1.4"/>
        <path d="M16 5Q17 2 20 2Q19 4 16 5Z" fill="var(--cream)"/>
        <path d="M23 8Q21 5 25 4Q29 1 31 6Q35 5 36 8Z" fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M6 8Q12 10 19 8Q24 7 38 9Q32 11 23 11Q12 11 6 8Z"
              fill="var(--art-flash)" stroke="var(--ink)" strokeWidth="1.3"/>
    </>,
    eagle: <>
        <path d="M2 8 11 4 22 7 33 4 42 8Z" fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M13 9 17 6 15 6Q17 1 23 1L27 4 25 6 28 9 23 8 21 11 19 8Z" fill="var(--text)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M25 3Q30 2 29 7L24 5Z" fill="var(--gold)" stroke="var(--ink)"/>
        <path d="M20 3 24 4 23 5Z" fill="var(--ink)"/>
    </>,
    star: <>
        <path d="M2 8Q22-3 42 8Z" fill="var(--art-stone)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M22 1 25 5 32 6 25 8 22 11 19 8 12 6 19 5Z" fill="var(--art-rim)" stroke="var(--ink)" strokeWidth="1.4"/>
        <path d="M22 2 19 6 22 6 22 10 25 6 22 6Z" fill="var(--text)"/>
    </>,
    stamp: <>
        <path d="M3 8 10 6 7 3 22 6 37 3 34 6 41 8Z" fill="var(--art-rim)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M16 2 27 1 28 10 17 11Z" fill="var(--art-deep)" stroke="var(--ink)" strokeWidth="1.5"/>
        <path d="M22 4C25 1 29 5 22 9C16 6 18 2 22 4Z" fill="var(--art-flash)"/>
    </>,
}

type Props = {finish: string, side: keyof typeof sides, crest: keyof typeof crests}

export default function TagTrim({finish, side, crest}: Props) {
    return <span className={`cosmetic-enamel cosmetic-trim cosmetic-${finish}`} aria-hidden="true">
        <span className="cosmetic-rails"/>
        {[0, 1].map(end => <svg key={end} className="cosmetic-end" viewBox="0 0 28 44" focusable="false" strokeLinejoin="round">
            {side === "orbit" && end === 1 ? comet : sides[side]}
            <path d="M21.5 12 27 22 21.5 32 16 22Z" fill="var(--art-rim)" stroke="var(--ink)" strokeWidth="1.5"/>
            <path d="M21.5 15 25.5 22 21.5 29 17.5 22Z" fill="var(--art-stone)" stroke="var(--ink)"/>
            <path d="M21.5 16 18.5 22H21.5Z" fill="var(--text)"/>
            <path d="M21.5 22H24.5L21.5 28Z" fill="var(--art-deep)"/>
        </svg>)}
        <svg className="cosmetic-finial" viewBox="0 0 44 44" preserveAspectRatio="none" focusable="false" strokeLinejoin="round">
            {crests[crest]}
            <path d="M6 36 2 40 14 39 22 43 30 39 42 40 38 36Z" fill="var(--art-rim)" stroke="var(--ink)" strokeWidth="1.6"/>
            <path d="M8 37H36L28 38 22 41 16 38Z" fill="var(--art-stone)"/>
            <path d="M18 37H26L22 40Z" fill="var(--art-lit)"/>
        </svg>
    </span>
}
