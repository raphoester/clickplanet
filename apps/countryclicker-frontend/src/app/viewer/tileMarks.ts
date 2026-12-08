import * as THREE from "three"

const CELL = 64
// Over the tiles, under the aim ring.
const LIFT = 1.004

export type TileMarks = {
    readonly object: THREE.Object3D
    // The tiles a virus infects, by wire id.
    show(infected: ReadonlySet<number>): void
    // A tile's spacing, in CSS pixels.
    resize(tilePx: number): void
    dispose(): void
}

// A purple dot where a virus spreads: a point, sized to the tile as the camera zooms.
export function createTileMarks(positions: Float32Array): TileMarks {
    const infected = marks(positions, drawInfection(lookOfThePage()), 1)
    return {
        object: infected.points,
        show(onInfected) {
            infected.place(onInfected)
        },
        resize(tilePx) {
            infected.material.size = tilePx * 1.3
        },
        dispose() {
            infected.dispose()
        },
    }
}

function marks(positions: Float32Array, texture: THREE.Texture, order: number) {
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute("position", new THREE.BufferAttribute(new Float32Array(0), 3))
    const material = new THREE.PointsMaterial({map: texture, transparent: true, depthWrite: false, sizeAttenuation: false, alphaTest: 0.05})
    const points = new THREE.Points(geometry, material)
    points.renderOrder = order
    points.frustumCulled = false
    return {
        points,
        material,
        place(tiles: ReadonlySet<number>) {
            const at = new Float32Array(tiles.size * 3)
            let i = 0
            for (const tile of tiles) {
                const from = (tile - 1) * 3
                if (from < 0 || from + 2 >= positions.length) continue
                at[i++] = positions[from] * LIFT
                at[i++] = positions[from + 1] * LIFT
                at[i++] = positions[from + 2] * LIFT
            }
            geometry.setAttribute("position", new THREE.BufferAttribute(at.subarray(0, i), 3))
        },
        dispose() {
            geometry.dispose()
            material.dispose()
            texture.dispose()
        },
    }
}

type Look = {ink: string, virus: string, virusLight: string}

function drawInfection(look: Look): THREE.Texture {
    return drawn((context) => {
        context.lineWidth = 5
        context.strokeStyle = look.ink
        context.fillStyle = look.virus
        context.beginPath()
        context.arc(CELL / 2, CELL / 2, 20, 0, Math.PI * 2)
        context.fill()
        context.stroke()
        context.fillStyle = look.virusLight
        context.beginPath()
        context.arc(CELL / 2 - 6, CELL / 2 - 6, 6, 0, Math.PI * 2)
        context.fill()
    })
}

function drawn(draw: (context: CanvasRenderingContext2D) => void): THREE.Texture {
    const canvas = document.createElement("canvas")
    canvas.width = CELL
    canvas.height = CELL
    const context = canvas.getContext("2d")
    if (!context) throw new Error("failed to get a 2d context for the tile marks")
    draw(context)
    const texture = new THREE.CanvasTexture(canvas)
    texture.colorSpace = THREE.SRGBColorSpace
    return texture
}

function lookOfThePage(): Look {
    const style = getComputedStyle(document.documentElement)
    const token = (name: string) => style.getPropertyValue(name).trim() || "#000"
    return {
        ink: token("--ink"),
        virus: token("--virus"),
        virusLight: token("--virus-light"),
    }
}
