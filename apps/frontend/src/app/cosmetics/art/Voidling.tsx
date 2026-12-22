import {Glint} from "./Enamel.tsx"

const moods = [Cheer, Cry, Truce, Shock]

// Each arm tapers back into the same wet silhouette. Leave the centre dark behind the eyes.
export default function Voidling({id, reaction}: {id: string, reaction: 0 | 1 | 2 | 3}) {
    const Mood = moods[reaction]
    return <>
        <defs>
            <radialGradient id={id + "-skin"} cx=".43" cy=".56" r=".55">
                <stop offset=".52" stopColor="var(--art-deep)"/>
                <stop offset=".83" stopColor="var(--art-edge)"/>
                <stop offset="1" stopColor="var(--art-stone)"/>
            </radialGradient>
            <linearGradient id={id + "-rim"} x2=".42" y2="1">
                <stop stopColor="var(--art-lit)"/>
                <stop offset=".34" stopColor="var(--art-rim)"/>
                <stop offset=".7" stopColor="var(--art-stone)"/>
                <stop offset="1" stopColor="var(--art-rim)"/>
            </linearGradient>
        </defs>
        <path d="M19 54Q22 37 41 29C52 24 43 14 29 21C37 6 57 9 60 23C67 8 82 12 86 2Q95 16 77 25
                 C103 29 109 45 110 64C112 80 125 78 120 62C135 76 121 101 104 94
                 C86 87 101 115 119 103C116 119 96 121 85 110Q71 99 84 120Q57 125 55 106
                 C46 106 54 130 27 119C37 115 39 103 31 106C19 112 8 110 5 98Q20 104 25 91
                 C4 98-3 72 11 62C8 79 16 78 19 54Z"
              fill={`url(#${id}-skin)`} stroke={`url(#${id}-rim)`} strokeWidth="3.5"/>
        <path d="M22 60C26 35 44 38 55 26Q54 34 43 40Q29 46 22 60ZM64 26Q66 17 81 13Q75 20 64 26Z
                 M82 31Q102 34 105 58Q100 43 82 31ZM9 80Q16 90 24 77Q19 94 9 80Z
                 M69 98Q52 99 41 91Q49 103 69 98ZM88 95Q93 117 111 112Q94 111 88 95Z
                 M106 75Q111 86 120 79Q113 93 106 75ZM59 102Q65 113 76 115Q63 118 59 102Z"
              fill="var(--art-stone)"/>
        <path d="M37 118Q44 117 47 108M94 107Q98 111 103 111M111 82 114 83"
              stroke="var(--art-rim)" strokeWidth="3" fill="none"/>
        <path d="M30 43 35 39M41 36 42 35M75 16 78 15M95 41 98 45M65 111 69 114"
              stroke="var(--art-flash)" strokeWidth="3.5"/>
        <Mood/>
    </>
}

function Cheer() {
    return <>
        <path d="M27 67Q40 28 56 63Q44 55 27 67ZM72 63Q88 28 101 67Q85 55 72 63Z" fill="var(--art-lit)"/>
        <path d="M40 69Q64 75 88 69Q64 113 40 69Z" fill="var(--coins-shade)" stroke="var(--art-flash)" strokeWidth="3"/>
        <path d="M43 70Q64 75 85 70L76 82 73 75H55L52 82Z" fill="var(--text)"/>
        <path d="M53 85Q64 77 75 85Q64 96 53 85Z" fill="var(--danger)"/>
        <path d="M26 3 33 16 48 17 37 27 39 42 26 35 13 41 16 26 7 15 21 15Z"
              fill="var(--gold)" stroke="var(--ink)" strokeWidth="4"/>
        <Glint x={34} y={19} scale={.65}/>
        <path d="M96 23 106 11M107 33 119 28M113 45 121 46" stroke="var(--gold-light)" strokeWidth="6"/>
        <path d="M26 73 32 71M96 71 102 73" stroke="var(--danger)" strokeWidth="5"/>
    </>
}

function Cry() {
    return <>
        <path d="M30 61C28 86-5 96 9 112C20 125 41 108 46 65ZM98 61C100 86 133 96 119 112C108 125 87 108 82 65Z"
              fill="var(--freeze-shade)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M36 69Q33 87 17 102M92 69Q95 87 111 102" fill="none" stroke="var(--freeze-light)" strokeWidth="7"/>
        <path d="M24 49Q41 51 53 40Q48 56 24 49ZM75 40Q87 51 104 49Q80 56 75 40Z" fill="var(--art-rim)"/>
        <path d="M27 59Q39 70 52 58M76 58Q89 70 101 59M49 85Q54 77 64 82Q74 77 79 85"
              stroke="var(--art-lit)" strokeWidth="6" fill="none"/>
        <path d="M15 10Q-6 39 10 39Q22 38 15 10ZM112 2Q93 26 109 27Q122 28 112 2Z"
              fill="var(--freeze)" stroke="var(--ink)" strokeWidth="4"/>
    </>
}

function Truce() {
    return <>
        <path d="M24 40Q-6 23 3 11Q10 2 21 11Q30-1 40 8Q50 20 24 40Z"
              fill="var(--coins)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M10 15 13 14" stroke="var(--cream)" strokeWidth="4"/>
        <ellipse cx="43" cy="56" rx="12" ry="15" fill="var(--art-lit)"/>
        <ellipse cx="46" cy="55" rx="7" ry="10" fill="var(--art-deep)"/>
        <circle cx="43" cy="51" r="3" fill="var(--text)"/>
        <path d="M72 64Q80 38 96 55Q83 55 72 64Z" fill="var(--art-lit)"/>
        <path d="M49 74Q64 91 79 74" stroke="var(--art-lit)" strokeWidth="5" fill="none"/>
        <path d="M66 81 72 89 76 77Z" fill="var(--art-lit)"/>
        <path d="M92 15C103 4 111 20 120 9L126 39C117 49 107 33 98 44Z"
              fill="var(--text)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M98 22Q105 18 110 20L107 36Q105 35 101 37Z" fill="var(--art-lit)"/>
        <path d="M92 13 114 110" stroke="var(--ink)" strokeWidth="8"/>
        <path d="M92 13 114 110" stroke="var(--gold)" strokeWidth="3"/>
        <path d="M84 95C109 102 130 90 115 80C116 91 97 82 91 86"
              fill="var(--art-deep)" stroke="var(--art-rim)" strokeWidth="3"/>
    </>
}

function Shock() {
    return <>
        <ellipse cx="42" cy="58" rx="14" ry="17" fill="var(--art-lit)"/>
        <ellipse cx="86" cy="58" rx="14" ry="17" fill="var(--art-lit)"/>
        <circle cx="39" cy="55" r="5" fill="var(--ink)"/>
        <circle cx="83" cy="55" r="5" fill="var(--ink)"/>
        <ellipse cx="64" cy="82" rx="9" ry="11" fill="var(--coins-shade)" stroke="var(--art-flash)" strokeWidth="4"/>
        <path d="M57 74 61 81 65 73ZM65 73 68 81 72 76Z" fill="var(--text)"/>
        <path d="M17 46C-20 29-8-4 14 11L9 22 18 26 12 34ZM27 45 21 34 29 23 19 19 24 8C50-6 59 22 27 45Z"
              fill="var(--coins)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M0 22 3 17M33 11 37 12" stroke="var(--cream)" strokeWidth="4"/>
        <path d="M93 19 100 6M105 29 115 21" stroke="var(--gold-light)" strokeWidth="6"/>
    </>
}
