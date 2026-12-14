// A wave, drawn as the icon set draws: two rolling lines in the text's colour.
export default function WaveIcon({size = 22}: {size?: number}) {
    return <svg className="wave-icon" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor"
                strokeWidth={2.4} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M2 9c2.5 0 2.5-3 5-3s2.5 3 5 3 2.5-3 5-3 2.5 3 5 3"/>
        <path d="M2 17c2.5 0 2.5-3 5-3s2.5 3 5 3 2.5-3 5-3 2.5 3 5 3"/>
    </svg>
}
