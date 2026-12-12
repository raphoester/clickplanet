import {Glint} from "./Enamel.tsx"

const moods = [Cheer, Cry, Peace, Shock]
const frill = "M10 77C8 36 34 15 64 15S120 36 118 77Q116 101 96 91Q84 106 64 95Q44 106 32 91Q12 101 10 77Z"

// A golden jellyfish with a blue headband and Palau's off-centre moon. The bell lifts above the trailing arms.
export default function Jellyfish({id, reaction}: {id: string, reaction: 0 | 1 | 2 | 3}) {
    const Mood = moods[reaction]
    return <g stroke="var(--ink)" strokeWidth="5" transform="translate(0 -2)">
        <defs>
            <radialGradient id={id + "-bell"} cx=".37" cy=".28" r=".75">
                <stop stopColor="var(--cream)"/>
                <stop offset=".62" stopColor="var(--gold)"/>
                <stop offset="1" stopColor="var(--action-light)"/>
            </radialGradient>
        </defs>
        <path d="M37 78Q45 101 34 107C23 123 55 130 62 102Q64 123 80 122C95 121 98 111 88 107Q81 100 88 84Z"
              fill="var(--gold-shade)"/>
        <path d="M27 81Q24 96 17 102C4 119 35 126 43 96M54 90C57 106 39 111 53 122Q69 130 75 98
                 M84 92C80 117 109 127 113 112Q115 107 106 103Q100 101 102 85" fill={`url(#${id}-glass)`}/>
        <path d="M19 111Q25 112 31 102M56 116L61 108M100 111L95 105"
              fill="none" stroke="var(--art-flash)" strokeWidth="4"/>
        <path d={frill} fill={`url(#${id}-bell)`}/>
        <path d="M13 74Q23 88 33 79Q42 95 64 88Q86 95 95 79Q105 88 115 74Q114 98 95 88Q84 103 64 92Q46 103 33 88Q13 97 13 74Z"
              fill="var(--gold-light)" stroke="none"/>
        <path d="M24 70H30M98 70H104" stroke="var(--action-light)" strokeWidth="8"/>
        <path d="M18 45Q29 19 63 17Q90 16 107 38Q75 29 18 45Z" fill="var(--xp-shade)" strokeWidth="4"/>
        <path d="M27 38Q47 15 91 29Q54 26 27 38Z" fill="var(--freeze)" stroke="none"/>
        <circle cx="54" cy="29" r="8" fill="var(--gold)" strokeWidth="3"/>
        <Mood/>
    </g>
}

function Cheer() {
    return <>
        <path d="M32 59Q42 38 52 57M75 57Q85 38 96 59" fill="none" strokeWidth="7"/>
        <path d="M43 66Q64 71 85 66Q81 89 64 89Q47 89 43 66Z" fill="var(--ink)"/>
        <path d="M51 81Q64 71 77 81Q64 94 51 81Z" stroke="none" fill="var(--action-light)"/>
        <path d="M21 4 29 13 41 13 35 24 38 35 25 32 15 39 14 26 7 18 19 15Z"
              fill="var(--gold)" strokeWidth="4"/>
        <path d="M93 25 101 15M105 34 118 30M112 46 122 49" stroke="var(--art-stone)" strokeWidth="6"/>
        <path d="M5 84 1 77M118 91 125 84" stroke="var(--action-light)" strokeWidth="6"/>
        <Glint x={27} y={18} scale={.65}/>
    </>
}

function Cry() {
    return <>
        <path d="M31 49Q45 52 53 43M75 43Q83 52 97 49" fill="none"/>
        <path d="M48 83Q64 60 80 83Q64 78 48 83Z" fill="var(--ink)"/>
        <path d="M28 59Q20 78 5 88C-8 113 40 122 47 62ZM100 59Q108 78 123 88C136 113 88 122 81 62Z"
              fill="var(--freeze-shade)" strokeWidth="4"/>
        <path d="M33 68Q30 84 15 94M95 68Q98 84 113 94" stroke="var(--freeze-light)" strokeWidth="7" fill="none"/>
        <path d="M25 57Q39 68 53 57M75 57Q89 68 103 57" fill="none" strokeWidth="7"/>
        <path d="M12 12Q-5 38 10 36Q22 34 12 12ZM101 2Q82 20 100 24Q114 25 101 2Z" fill="var(--freeze)" strokeWidth="4"/>
    </>
}

function Peace() {
    return <>
        <path d="M33 60Q40 43 51 57M76 58 92 50 86 59 95 61M51 70Q64 85 77 70" fill="none" strokeWidth="6"/>
        <path d="M25 39Q-8 22 3 12Q9 5 21 13Q29 0 39 9Q49 18 25 39Z" fill="var(--action)" strokeWidth="4"/>
        <path d="M9 17 12 16" stroke="var(--cream)" strokeWidth="4"/>
        <path d="M101 44C109 38 120 47 125 39L120 12C112 21 103 10 95 17Z" fill="var(--text)" strokeWidth="4"/>
        <path d="M94 15 113 111" strokeWidth="8"/>
        <path d="M94 15 113 111" stroke="var(--gold)" strokeWidth="3"/>
        <path d="M94 90C101 73 125 80 121 94Q118 103 105 102Q93 101 94 90Z" fill="var(--art-stone)"/>
        <path d="M99 90 105 87" stroke="var(--art-flash)" strokeWidth="4"/>
    </>
}

function Shock() {
    return <>
        <ellipse cx="42" cy="58" rx="14" ry="15" fill="var(--text)"/>
        <ellipse cx="86" cy="58" rx="14" ry="15" fill="var(--text)"/>
        <circle cx="39" cy="57" r="5" fill="var(--ink)" stroke="none"/>
        <circle cx="83" cy="57" r="5" fill="var(--ink)" stroke="none"/>
        <ellipse cx="64" cy="81" rx="9" ry="11" fill="var(--ink)"/>
        <path d="M60 86Q64 81 69 86Z" fill="none" stroke="var(--action-light)" strokeWidth="3"/>
        <path d="M18 44Q-9 33-5 16Q0 3 15 12L10 22 19 25 13 32ZM27 41 22 33 29 23 19 19 25 9Q41 0 46 15Q49 25 27 41Z"
              strokeWidth="4" fill="var(--action)"/>
        <path d="M1 22 4 17M33 12 36 13" stroke="var(--cream)" strokeWidth="4"/>
        <path d="M93 16 99 5M104 27 114 21" stroke="var(--gold-light)" strokeWidth="6"/>
    </>
}
