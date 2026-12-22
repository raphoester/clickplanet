import {useId} from "react"
import {cosmeticSets} from "../cosmeticSets.ts"
import {Enamel, Glint} from "./Enamel.tsx"
import Jellyfish from "./Jellyfish.tsx"
import Voidling from "./Voidling.tsx"

type Reaction = 0 | 1 | 2 | 3
const sets = Object.values(cosmeticSets)
const faces = {globe: Globe, eagle: Eaglet, jellyfish: Jellyfish, void: Voidling}
const expressions = [Joy, Tears, Truce, Betrayal]
const poses = ["rotate(-8 64 66)", "translate(0 14) scale(1 .9)", "rotate(6 64 66)", "translate(3 4) rotate(9 64 66)"]

export function EmoteArt({design, reaction}: {design: string, reaction: Reaction}) {
    const id = useId()
    const set = sets.find(set => set.emotes.id === design)
    if (!set && design !== "emotes.rivals") return null
    if (!Number.isInteger(reaction) || !expressions[reaction]) return null

    const face = set?.emotes.face ?? "globe"
    const Character = faces[face]
    const Expression = expressions[reaction]
    return <svg className={`cosmetic-enamel cosmetic-emote cosmetic-${set?.finish ?? "rivals"}`}
                aria-hidden="true" focusable="false" viewBox="-4 -4 136 136" width="3em" height="3em"
                strokeLinejoin="round" strokeLinecap="round">
        {face !== "void" && <Enamel id={id}/>}
        <g transform={poses[reaction]}>
            <Character id={id} reaction={reaction}/>
            {(face === "globe" || face === "eagle") && <Expression eagle={face === "eagle"} id={id}/>}
        </g>
    </svg>
}

type Face = {id: string, eagle: boolean}

function Globe({id}: {id: string}) {
    return <>
        <circle cx="64" cy="69" r="48" stroke="var(--ink)" strokeWidth="6" fill={`url(#${id}-glass)`}/>
        <path d="M22 51 35 36 44 31 56 33 60 41 48 43 40 52 38 61 24 68 25 86 19 75Z
                 M81 28 101 43 105 53 89 47 80 50 71 42ZM108 67 110 81 102 96 87 108 78 106 86 94 98 88 95 78Z"
              fill="var(--art-flash)"/>
        <path d="M35 88Q67 113 108 81Q97 107 69 114Q39 115 24 87Z" fill="var(--art-deep)" opacity=".42"/>
        <path d="M28 52Q37 33 56 29M66 28H69" stroke="var(--text)" strokeWidth="5" fill="none"/>
        <path d="M25 67Q64 53 103 67M64 24Q31 67 64 114Q97 67 64 24" fill="none" stroke="var(--text)"
              strokeWidth="2" opacity=".23"/>
        <circle cx="64" cy="69" r="48" stroke="var(--ink)" strokeWidth="5" fill="none"/>
    </>
}

function Eaglet({id}: {id: string}) {
    return <g stroke="var(--ink)" strokeWidth="5">
        <path d="M33 87 87 80 110 95 120 115 102 109 98 118 84 108Q50 122 22 107Z" fill={`url(#${id}-glass)`}/>
        <path d="M30 107Q76 119 93 98" fill="none" stroke="var(--art-flash)" strokeWidth="3"/>
        <path d="M18 77 9 89 28 90 22 99 47 96 64 108 79 96 104 100 99 89 118 87 108 74Q117 30 72 26
                 L78 14Q66 13 55 25L38 19 42 32Q12 39 18 77Z" fill={`url(#${id}-pearl)`}/>
        <path d="M28 55Q33 40 49 37L44 45 63 34 57 43 91 39Q68 29 60 34L70 20 55 32 45 27 49 34Q31 35 28 55Z"
              fill="var(--text)" stroke="none"/>
        <path d="M27 81 42 88 35 93 51 90 64 101 78 90 91 93 85 88 106 80"
              fill="var(--text-muted)" stroke="none" opacity=".7"/>
        <path d="M29 76 31 71M36 77 38 72M91 77 93 72M98 76 100 71"
              fill="none" stroke="var(--art-flash)" strokeWidth="3"/>
    </g>
}

function Beak({id}: {id: string}) {
    return <g strokeLinejoin="round">
        <path d="M48 75Q62 55 80 75L64 86Z" fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M52 74 64 71 76 74 64 82Z" fill="var(--gold-shade)"/>
        <path d="M56 72 62 69" stroke="var(--text)" strokeWidth="2.5"/>
    </g>
}

function Mitt({id}: {id: string}) {
    return <g stroke="var(--ink)" strokeWidth="4" strokeLinejoin="round">
        <path d="M-9 12Q-19 2-12-7Q-12-14-6-12Q0-17 4-12Q11-13 12-6Q21 0 10 12Q0 16-9 12Z" fill={`url(#${id}-pearl)`}/>
        <path d="M-6-11V-6M3-11V-7M12-6Q2-6 4 1L8 3" fill="none" strokeWidth="2.8"/>
    </g>
}

function Joy({id, eagle}: Face) {
    return <>
        <path d="M34 63Q44 39 54 62M74 62Q85 39 95 63" fill="none" stroke="var(--ink)" strokeWidth="7"/>
        <path d="M44 74Q63 80 84 74Q81 100 64 100Q47 100 44 74Z" fill="var(--ink)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M53 91Q65 82 75 91Q65 106 53 91Z" fill="var(--danger)"/>
        {eagle ? <Beak id={id}/> : <path d="M48 77Q64 81 80 77L76 83H52Z" fill="var(--text)"/>}
        <g transform="translate(22 61) rotate(-23)"><Mitt id={id}/></g>
        <g transform="translate(107 63) rotate(23)"><Mitt id={id}/></g>
        <path d="M25 13 30 23 41 25 32 33 34 43 24 38 14 43 16 32 8 24 20 23Z"
              fill="var(--gold)" stroke="var(--ink)" strokeWidth="4"/>
        {eagle
            ? <g transform="rotate(13 100 20)">
                <path d="M87 7Q98 2 116 9L111 27Q100 21 87 27Z" fill="var(--text)" stroke="var(--ink)" strokeWidth="4"/>
                <path d="M89 16Q99 12 112 18L110 24Q101 20 89 24Z" fill="var(--art-stone)"/>
                <path d="M86 7V42" stroke="var(--ink)" strokeWidth="4"/>
            </g>
            : <path d="M86 17 96 5M101 28 114 23M106 36 115 40" stroke="var(--gold-light)" strokeWidth="6"/>}
        <path d="M14 93 20 99M103 101 110 95" stroke="var(--danger)" strokeWidth="6"/>
        <Glint x={34} y={28} scale={.65}/>
    </>
}

function Tears({id, eagle}: Face) {
    return <>
        <path d="M32 46Q45 50 53 40M75 40Q83 50 96 46" stroke="var(--ink)" strokeWidth="5" fill="none"/>
        <path d="M44 91Q64 64 84 91Q65 88 44 91Z" fill="var(--ink)" stroke="var(--ink)" strokeWidth="5"/>
        {eagle && <Beak id={id}/>}
        <path d="M36 61Q14 87 18 105Q28 130 44 106L49 62ZM92 61Q114 87 110 105Q100 130 84 106L79 62Z"
              fill="var(--freeze-shade)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M37 69Q24 93 27 103M91 69Q104 93 101 103" stroke="var(--freeze-light)" strokeWidth="6" fill="none"/>
        <path d="M31 58Q42 68 54 57M74 57Q86 68 97 58" stroke="var(--ink)" strokeWidth="8" fill="none"/>
        {eagle
            ? <path d="M21 13Q2 35 17 37Q30 38 21 13ZM104 7Q85 31 100 32Q115 31 104 7Z"
                    stroke="var(--ink)" fill="var(--freeze)" strokeWidth="4"/>
            : <path d="M25 22 12 35M38 5 31 12M94 5 86 13M112 20 103 29" stroke="var(--freeze)" strokeWidth="6"/>}
    </>
}

function Truce({id, eagle}: Face) {
    return <>
        <path d="M33 63Q42 46 53 62M75 62 91 56 82 64 93 66" fill="none" stroke="var(--ink)" strokeWidth="6"/>
        <path d="M48 74Q65 95 80 74" fill="none" stroke="var(--ink)" strokeWidth="6"/>
        {eagle && <Beak id={id}/>}
        <path d="M94 32Q69 22 77 10Q83 3 92 11Q101-1 109 9Q116 18 94 32Z"
              fill="var(--coins)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M83 14 85 13" stroke="var(--cream)" strokeWidth="3"/>
        <path d="M105 78Q92 76 96 58Q109 62 105 78ZM110 59Q122 55 119 39Q107 46 110 59Z
                 M96 89Q118 95 122 70Q106 69 96 89Z" fill="var(--gain)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M112 35Q113 76 78 104" stroke="var(--ink)" fill="none" strokeWidth="6"/>
        <path d="M112 35Q113 76 78 104" stroke="var(--gold-light)" fill="none" strokeWidth="2.5"/>
        <g transform="translate(86 100) rotate(-12)"><Mitt id={id}/></g>
        <Glint x={23} y={28}/>
    </>
}

function Betrayal({id, eagle}: Face) {
    return <>
        <g stroke="var(--ink)" strokeWidth="4.5">
            <ellipse cx="46" cy="58" rx="14" ry="17" fill="var(--text)"/>
            <ellipse cx="86" cy="58" rx="14" ry="17" fill="var(--text)"/>
            <path d="M34 39 51 32M76 32 94 38" fill="none"/>
            <ellipse cx="64" cy="87" rx="11" ry="13" fill="var(--ink)"/>
        </g>
        <path d="M60 94Q64 88 69 93Q66 98 60 94Z" fill="var(--danger)"/>
        {eagle && <Beak id={id}/>}
        <g fill="var(--ink)">
            <circle cx="42" cy="55" r="6"/>
            <circle cx="82" cy="55" r="6"/>
        </g>
        <path d="M21 57Q-14 40-6 22Q1 8 17 21L11 34 23 36 15 45Z
                 M30 54 24 44 32 33 20 30 25 17Q35 1 48 12Q64 25 30 54Z"
              stroke="var(--ink)" strokeWidth="4" fill="var(--coins)"/>
        <path d="M-1 29 3 24M35 16 39 16" stroke="var(--cream)" strokeWidth="4"/>
        <path d="M101 26 110 13M108 35 119 31" fill="none" stroke="var(--gold)" strokeWidth="6"/>
    </>
}
