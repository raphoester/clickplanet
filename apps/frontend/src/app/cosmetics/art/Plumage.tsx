import {Glint} from "./Enamel.tsx"

// Each piece runs under the bezel so the two ends still meet a short name.
export function Sunwing({id}: {id: string}) {
    const metal = `url(#${id}-metal)`
    const pearl = `url(#${id}-pearl)`
    return <g stroke="var(--ink)" strokeWidth="2" strokeLinejoin="round">
        <path d="M206 70Q102 61 24 20Q32 53 62 76L44 70Q53 103 86 119L68 116Q82 145 116 153L104 164
                 143 163 131 179 209 154Z" fill={metal} strokeWidth="5"/>
        <path d="M189 76Q101 65 36 32Q53 76 151 94L184 93Z" fill={pearl}/>
        <path d="M169 101Q101 95 59 82Q80 114 144 121L176 115Z" fill={pearl}/>
        <path d="M167 123Q126 132 82 124Q98 142 138 147L173 139Z" fill={`url(#${id}-glass)`}/>
        <path d="M168 91 79 65 106 81 140 94 92 90 125 108 95 105 145 136 179 117Z" fill={metal}/>
        <path fill="var(--text)" stroke="none" d="M47 44Q93 67 156 76Q101 75 58 57ZM71 90Q87 98 105 102L86 102Z"/>
        <path d="M32 28Q99 64 172 68M52 77 94 90M76 121 106 124M98 130 127 136"
              stroke="var(--art-lit)" strokeWidth="2.5" fill="none"/>
        <path d="M127 75 149 81 142 87ZM116 98 139 102 132 108Z" stroke="none" fill="var(--art-edge)"/>
        <path d="M97 160 84 164 94 170 99 180 104 168 115 165Z" fill="var(--art-rim)"/>
    </g>
}

export function Ice({id}: {id: string}) {
    return <g strokeLinejoin="round">
        <path d="M200 86 166 32 148 67 105 12 96 81 35 54 62 116 43 139 86 148 74 188 130 169 143 196 199 149Z"
              fill={`url(#${id}-glass)`} stroke="var(--ink)" strokeWidth="5"/>
        <path d="M44 62 110 107 109 24 140 76 169 44 185 80 165 136 89 178 98 141 56 136 73 115Z"
              fill={`url(#${id}-metal)`}/>
        <path d="M43 61 93 86 110 109ZM105 22 107 104 94 86ZM111 24 145 71 131 81ZM52 136 67 119 95 138Z
                 M81 180 96 145 119 148ZM137 169 151 155 144 187Z" fill="var(--text)" opacity=".92"/>
        <path d="M43 61 79 110 108 110ZM105 111 80 117 100 137 149 120ZM110 103 112 39 131 79Z
                 M99 143 89 170 133 131ZM158 57 167 41 179 66Z" fill="var(--art-deep)" opacity=".75"/>
        <path d="M60 81 93 108 118 107 113 124 98 137 82 173M126 94 108 62M98 137 70 116"
              stroke="var(--art-lit)" strokeWidth="2.4" fill="none"/>
        <path d="M48 157 59 163 55 179 43 171ZM71 28 82 38 76 55 66 44Z"
              fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="3"/>
        <Glint x={108} y={31} scale={.65}/>
    </g>
}

export function Wave({id}: {id: string}) {
    return <g strokeLinejoin="round">
        <path d="M211 83C160 96 142 58 107 40Q44 8 21 81L38 75Q31 98 50 108Q66 115 73 99
                 C56 102 49 74 70 76C107 75 93 145 23 126Q25 157 83 165L68 176Q134 201 201 145Z"
              stroke="var(--ink)" strokeWidth="5" fill={`url(#${id}-glass)`}/>
        <path d="M29 73Q55 13 113 48Q134 60 163 85Q150 92 124 76Q119 90 106 82Q114 116 93 125
                 Q85 122 95 108Q95 76 73 71Q51 65 54 90C57 106 31 88 47 67Z"
              fill={`url(#${id}-pearl)`} stroke="var(--ink)" strokeWidth="2"/>
        <path d="M104 85Q111 145 33 137Q103 175 139 111Q124 121 118 117Q120 97 104 85Z"
              fill="var(--art-stone)"/>
        <path d="M31 135Q77 155 111 120Q84 157 50 148ZM85 173Q146 152 140 101Q124 134 101 139
                 L108 144Q86 152 66 153L102 157Z" fill="var(--art-deep)"/>
        <path d="M31 136Q83 152 104 121M47 60Q77 28 116 59M97 172Q132 163 147 133"
              fill="none" stroke="var(--art-lit)" strokeWidth="3" strokeLinecap="round"/>
        <path d="M41 54Q46 41 67 39L54 50ZM68 66Q85 63 89 74L81 72ZM99 64Q113 57 124 70Z" fill="var(--text)"/>
        <g fill={`url(#${id}-pearl)`} stroke="var(--ink)" strokeWidth="2">
            <circle cx="40" cy="113" r="5"/>
            <circle cx="63" cy="117" r="3.5"/>
            <circle cx="119" cy="24" r="6"/>
            <circle cx="135" cy="40" r="3.2"/>
            <circle cx="54" cy="177" r="4"/>
        </g>
        <path d="M72 21Q54 30 55 16Q58 8 72 21ZM16 107Q33 115 24 119Q14 120 16 107Z" fill="var(--art-flash)"/>
    </g>
}

export function Feathers({id}: {id: string}) {
    const pearl = `url(#${id}-pearl)`
    const glass = `url(#${id}-glass)`
    return <g stroke="var(--ink)" strokeWidth="3.5" strokeLinejoin="round">
        <path d="M186 72Q115 19 42 13Q45 41 76 62L25 46Q34 88 76 106L44 107Q65 145 115 152
                 L85 167Q126 185 182 151Z" fill={`url(#${id}-metal)`} strokeWidth="5"/>
        <path d="M176 76Q120 35 50 20Q54 32 72 46L86 50 79 54Q108 78 149 91Z" fill={pearl}/>
        <path d="M157 92Q92 66 35 55Q38 73 69 84L83 85 77 91Q98 108 149 114Z" fill={pearl}/>
        <path d="M145 117Q92 115 54 113Q66 128 86 131L96 128 91 135Q103 144 146 149Z" fill={glass}/>
        <path d="M142 145 99 166Q118 173 151 159Z" fill={glass}/>
        <path d="M61 29Q129 50 154 79L135 75ZM47 64 136 98 111 95Z" fill="var(--text-muted)" stroke="none"/>
        <path d="M81 120Q111 127 139 124M112 165 142 151" stroke="var(--art-flash)" strokeWidth="2.5" fill="none"/>
        <path d="M154 99Q133 81 110 84Q113 101 126 102L104 102Q114 119 135 120L116 121Q131 139 156 140Z"
              fill={pearl} strokeWidth="2"/>
        <path d="M133 34 125 24 130 16 142 30ZM62 150 73 158 61 169 52 159Z"
              fill={glass} strokeWidth="2"/>
    </g>
}

// An open envelope behind the matching postage stamp.
export function AirMail({id}: {id: string}) {
    return <g stroke="var(--ink)" strokeLinejoin="round">
        <path d="M22 58 116 14 204 91 174 163 94 185 43 139Z"
              fill={`url(#${id}-metal)`} strokeWidth="5"/>
        <path d="M30 62 114 23 194 93 164 152 94 175 49 135Z"
              fill={`url(#${id}-glass)`} strokeWidth="3"/>
        <path d="M31 63 114 25 86 83Z" fill="var(--art-flash)" strokeWidth="2"/>
        <path d="M113 28 143 58 112 78 87 83Z" fill="var(--art-deep)" stroke="none"/>
        <path d="M22 58 108 90 192 80 168 160 66 162 44 138Z"
              fill={`url(#${id}-pearl)`} strokeWidth="5"/>
        <path d="M44 138 88 96 130 113 165 159 66 162Z" fill={`url(#${id}-glass)`} strokeWidth="3"/>
        <path d="M22 58 105 85 187 79 158 126 86 105Z" fill={`url(#${id}-pearl)`} strokeWidth="3"/>
        <path d="M34 68 47 72 59 81 47 78ZM59 76 73 81 86 92 72 87ZM86 85 100 90 114 102 100 98Z"
              fill="var(--art-stone)" stroke="none"/>
        <path d="M36 83 47 124 55 116ZM73 150 142 154 84 157Z" fill="var(--art-lit)" stroke="none"/>
        <path d="M37 145 50 161 32 156ZM61 171 78 176 69 186Z" fill="var(--art-flash)" strokeWidth="3"/>
    </g>
}
