import {CSSProperties, ReactNode, useState} from "react"

const SPARKS = 36

const SHAPES = ["moment-spark", "moment-spark moment-spark-long", "moment-spark moment-spark-dot"]

type Spark = {x: number, y: number, spin: number, delay: number, color: string, shape: string}

function sparksOf(colors: string[]): Spark[] {
    return Array.from({length: SPARKS}, (_, i) => {
        const angle = (i / SPARKS + Math.random() * 0.02) * 2 * Math.PI
        const reach = 0.5 + Math.random() * 0.5
        return {
            x: Math.cos(angle) * reach,
            y: Math.sin(angle) * reach,
            spin: (Math.random() * 2 - 1) * 540,
            delay: Math.random() * 90,
            color: colors[i % colors.length],
            shape: SHAPES[i % SHAPES.length],
        }
    })
}

export type MomentMedalProps = {
    // The sparks' colours, when the hero lands with a burst of them.
    sparks?: string[]
    // The hero spins in before it lands, then floats.
    spin?: boolean
    className?: string
    children: ReactNode
}

// The hero of a moment that hands something over: it lands at --impact in the middle of its own rays, with a ring
// going out and sparks flying, then floats.
export default function MomentMedal({sparks, spin = true, className, children}: MomentMedalProps) {
    const [shown] = useState(() => sparks ? sparksOf(sparks) : [])
    return <div className={className ? `moment-medal ${className}` : "moment-medal"}>
        <div className="moment-rays" aria-hidden="true"/>
        <div className="moment-wave" aria-hidden="true"/>
        {shown.length > 0 && <div className="moment-sparks" aria-hidden="true">
            {shown.map((spark, i) => <i key={i}
                                        className={spark.shape}
                                        style={{
                                            "--x": spark.x,
                                            "--y": spark.y,
                                            "--spin": `${spark.spin}deg`,
                                            "--delay": `${spark.delay}ms`,
                                            "--spark": spark.color,
                                        } as CSSProperties}/>)}
        </div>}
        <span className="moment-float">
            {spin ? <span className="moment-spin">{children}</span> : children}
        </span>
    </div>
}
