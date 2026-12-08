import * as THREE from "three"

const CELL = 64
// Over the tiles, under the aim ring.
const LIFT = 1.004

export type TileMarks = {
    readonly object: THREE.Object3D
    // The tiles a box lies on, and the tiles a virus infects, by wire id.
    show(boxes: ReadonlySet<number>, infected: ReadonlySet<number>): void
    // A tile's spacing, in CSS pixels.
    resize(tilePx: number): void
    dispose(): void
}

// The marks on the tiles: a gold box where a box lies, a purple dot where a virus spreads. Each a point, sized to the
// tile as the camera zooms.
export function createTileMarks(positions: Float32Array): TileMarks {
    const look = lookOfThePage()
    const boxes = marks(positions, drawBox(look), 2)
    const infected = marks(positions, drawInfection(look), 1)
    const object = new THREE.Group()
    object.add(infected.points, boxes.points)
    return {
        object,
        show(onBoxes, onInfected) {
            boxes.place(onBoxes)
            infected.place(onInfected)
        },
        resize(tilePx) {
            boxes.material.size = tilePx * 2.4
            infected.material.size = tilePx * 1.3
        },
        dispose() {
            boxes.dispose()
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

type Look = {ink: string, gold: string, goldShade: string, cream: string, virus: string, virusLight: string}

// ClickPlanet's box (its bonus box's look): gold, ink outline, a cream ribbon across.
function drawBox(look: Look): THREE.Texture {
    return drawn((context) => {
        context.lineJoin = "round"
        context.lineWidth = 5
        context.strokeStyle = look.ink
        context.fillStyle = look.gold
        rounded(context, 10, 14, 44, 40, 7)
        context.fill()
        context.stroke()
        context.fillStyle = look.goldShade
        rounded(context, 10, 14, 44, 12, 7)
        context.fill()
        context.stroke()
        context.fillStyle = look.cream
        context.fillRect(28, 16, 8, 36)
        context.strokeRect(28, 16, 8, 36)
    })
}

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

function rounded(context: CanvasRenderingContext2D, x: number, y: number, width: number, height: number, radius: number) {
    context.beginPath()
    context.roundRect(x, y, width, height, radius)
}

function lookOfThePage(): Look {
    const style = getComputedStyle(document.documentElement)
    const token = (name: string) => style.getPropertyValue(name).trim() || "#000"
    return {
        ink: token("--ink"),
        gold: token("--gold"),
        goldShade: token("--gold-shade"),
        cream: token("--cream"),
        virus: token("--virus"),
        virusLight: token("--virus-light"),
    }
}
