import {Glint, Mirror} from "./Enamel.tsx"

// The outside curl and the bead on its tip stay clear of even the widest nameplate.
export function Tendrils({id}: {id: string}) {
    return <g strokeLinejoin="round" strokeLinecap="round">
        <defs>
            <linearGradient id={id + "-membrane"} x2=".12" y2="1">
                <stop stopColor="var(--art-stone)"/>
                <stop offset=".23" stopColor="var(--ink)"/>
                <stop offset=".72" stopColor="var(--ink)"/>
                <stop offset=".94" stopColor="var(--art-edge)"/>
                <stop offset="1" stopColor="var(--art-rim)"/>
            </linearGradient>
        </defs>
        <g fill={`url(#${id}-membrane)`} stroke="var(--art-rim)" strokeWidth="2.6">
            <path d="M181 76C157 72 153 38 116 38C90 38 79 21 91 8C61 23 71 59 103 66
                     C74 72 11 35 50 14C8 18 2 65 40 95C75 121 97 91 139 142L192 122Z"/>
            <path d="M182 127C130 100 105 165 51 149C28 142 30 126 43 128C27 113 8 137 25 160
                     C40 181 86 180 100 164C82 193 48 183 49 207C72 186 112 218 141 168L178 152Z"/>
            <path d="M175 89C137 44 108 122 67 87C22 49-9 96 10 119C10 95 27 94 44 119
                     C73 163 106 124 126 139Q149 153 185 149Z"/>
        </g>
        <path fill="var(--art-stone)" d="M35 28C11 63 59 89 109 78C77 101 4 76 35 28ZM79 30Q90 50 117 45
                 Q141 45 150 69C122 47 93 71 79 30ZM40 90C88 134 107 83 145 87C108 96 89 159 40 90Z
                 M28 140C29 175 92 161 108 145C89 175 24 179 28 140ZM80 194Q124 178 113 152
                 C139 150 123 193 80 194Z"/>
        <path fill="var(--art-rim)" d="M19 48Q24 77 63 82Q28 83 19 48ZM80 33Q93 48 114 44Q94 54 80 33Z
                 M6 103C14 71 43 76 58 89C32 80 14 82 6 103ZM53 116C85 147 106 94 135 94C110 102 80 158 53 116Z
                 M26 151Q44 175 79 161Q48 180 26 151ZM96 188Q114 177 117 164Q120 181 96 188Z"/>
        <path d="M28 34Q21 50 33 61M39 66l4 2M90 45l5 2M18 88q10-6 21-4M61 125q8 5 17 2M41 164l6 2"
              stroke="var(--art-lit)" strokeWidth="3.5" fill="none"/>
        <g fill="var(--ink)" stroke="var(--art-rim)" strokeWidth="2.5">
            <path d="M61 23C47 37 52 50 62 47Q73 45 61 23ZM94 53Q79 55 68 48Q74 63 94 53Z"/>
            <circle cx="18" cy="181" r="7"/>
            <circle cx="34" cy="195" r="3.5"/>
        </g>
        <path d="M59 34l-1 4M16 179l1-1" stroke="var(--art-flash)" strokeWidth="3"/>
        <Glint x={37} y={84} scale={.65}/>
    </g>
}

export function VoidHeart({id}: {id: string}) {
    return <>
        <Mirror id={id + "-vessel"} width={200}>
            <path d="M4 53C22 29 49 45 60 41Q25 37 26 12C38 34 63 13 95 33L100 56Q72 64 48 52Q28 44 4 53Z"
                  fill="var(--ink)" stroke="var(--art-rim)" strokeWidth="2.5"/>
            <path d="M18 46Q29 41 45 45ZM39 26Q71 22 85 34Q67 28 56 33Z" fill="var(--art-flash)"/>
        </Mirror>
        <g className="cosmetic-void-heart">
            <path d="M80 27Q87 13 73 9L86 4Q93 7 94 18C98 0 124 1 124 17Q118 10 111 19
                     C136 17 131 55 109 65C88 58 66 44 80 27Z"
                  fill={`url(#${id}-membrane)`} stroke="var(--art-flash)" strokeWidth="2.8"/>
            <path d="M79 37Q83 24 93 23Q104 22 106 28Q93 26 89 46ZM114 22Q122 22 123 31
                     Q123 46 107 60Q125 35 114 22Z" fill="var(--art-stone)"/>
            <path d="M94 21Q103 20 109 32Q97 37 105 54Q95 45 103 33Q90 35 85 42Q89 32 102 30Z"
                  fill="var(--void-muscle)"/>
            <path d="M80 34Q82 27 89 26M99 16Q101 9 109 9M118 25l2 3" fill="none"
                  stroke="var(--art-lit)" strokeWidth="3" strokeLinecap="round"/>
        </g>
    </>
}
