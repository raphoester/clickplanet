type Vessel = [x: number, y: number, z: number, radius: number]
type Vein = [x: number, y: number, radius: number]
type Warp = (x: number, y: number) => [number, number]
const span = 248

// The muscle is a height field. Each contraction changes the volumes, then
// the vessels and surface normals are rebuilt in the new pose.
export function heartAnatomy(d = 2) {
    const {abs, sqrt, sin, cos, exp, min, max, floor, ceil, hypot} = Math
    const w = Math.round(span * d),
        c = w / 2,
        N = w * w
    const canvas = document.createElement("canvas")
    canvas.width = canvas.height = w
    const g = canvas.getContext("2d")!,
        im = g.createImageData(w, w),
        rgba = im.data
    const F = () => new Float32Array(N)
    const depth = F(),
        profile = F(),
        veins = F(),
        dermis = F(),
        small = F(),
        ripple = F(),
        sheath = F(),
        kind = new Uint8Array(N)
    let seed = 885734
    const rnd = () => (seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 4294967296
    const values = new Float32Array(65536)
    for (let i = 0; i < values.length; i++) values[i] = rnd() - 0.5
    function noise(x: number, y: number) {
        const u = floor(x),
            v = floor(y),
            n = ((v & 255) << 8) + (u & 255),
            q = ((v & 255) << 8) + ((u + 1) & 255)
        let a = x - u,
            b = y - v
        a *= a * (3 - 2 * a)
        b *= b * (3 - 2 * b)
        return (
            ((1 - a) * values[n] + a * values[q]) * (1 - b) +
            b * ((1 - a) * values[(n + 256) & 65535] + a * values[(q + 256) & 65535])
        )
    }
    for (let y = 0; y < w; y++)
        for (let x = 0; x < w; x++) {
            const i = y * w + x,
                u = (x - c) / d,
                v = (y - c) / d
            const a = noise(u * 0.18 + 11, v * 0.18),
                b = noise(u * 0.8, v * 0.8),
                k = noise(u * 0.054, v * 0.054)
            const twist = 0.37 * u + 0.77 * v + 0.003 * u * u + 0.0045 * v * v
            dermis[i] =
                k * 1.1 +
                0.179 * a +
                0.054 * b +
                0.094 * sin(twist + 3.1 * k + 1.2 * a) +
                0.035 * cos(twist * 2.7 + 2.6 * k + a * 0.54)
            small[i] = 0.7 * noise(u * 0.41, v * 0.41) + 0.3 * b + 0.15 * (rnd() - 0.5)
            ripple[i] = 0.49 * k + 0.093 * a + 0.035 * b
        }
    const clamp = (x: number) => min(1, max(0, x))
    const p8 = (a: number) => {
        a *= a
        a *= a
        return a * a
    }
    function interp(a: number, b: number, c: number, d: number, t: number) {
        return b + 0.5 * t * (c - a + t * (2 * a - 5 * b + 4 * c - d + t * (3 * (b - c) + d - a)))
    }
    function samples(points: Vessel[], step: number, draw: (...point: Vessel) => void) {
        for (let j = 1; j < points.length; j++) {
            const a = points[max(0, j - 2)],
                b = points[j - 1],
                z = points[j],
                e = points[min(points.length - 1, j + 1)]
            const L = ceil(hypot(z[0] - b[0], z[1] - b[1]) / step) || 1
            for (let k = 0; k <= L; k++) {
                const t = k / L
                draw(
                    interp(a[0], b[0], z[0], e[0], t),
                    interp(a[1], b[1], z[1], e[1], t),
                    interp(a[2], b[2], z[2], e[2], t),
                    interp(a[3], b[3], z[3], e[3], t)
                )
            }
        }
    }
    function lobe(x: number, y: number, z: number, rx: number, ry: number, rz: number, a: number, id: number, soft = 0) {
        const B = sin(a),
            A = cos(a),
            bx = sqrt(A * A * rx * rx + B * B * ry * ry),
            by = sqrt(B * B * rx * rx + A * A * ry * ry)
        const x0 = max(2, ceil(c + d * (x - bx))),
            x1 = min(w - 3, floor(c + d * (x + bx))),
            y0 = max(2, ceil(c + d * (y - by))),
            y1 = min(w - 3, floor(c + d * (y + by)))
        for (let Y = y0; Y <= y1; Y++) {
            const off = Y * w,
                v = (Y - c) / d - y
            for (let X = x0; X <= x1; X++) {
                const u = (X - c) / d - x,
                    xx = (A * u + B * v) / rx,
                    yy = (A * v - B * u) / ry,
                    F = 1 - xx * xx - yy * yy
                if (F <= 0) continue
                const i = off + X,
                    k = z + rz * sqrt(F),
                    h = depth[i],
                    e = abs(k - h)
                if (k > h) {
                    depth[i] = k
                    kind[i] = id
                }
                if (e < soft) depth[i] += (soft - e) ** 2 / (4 * soft)
            }
        }
    }
    function vessel(route: Vessel[], id = 3, strain = 1) {
        samples(route, 0.75, (x, y, z, r) => {
            r *= strain
            if (r <= 0.05) return
            const X = x * d + c,
                Y = y * d + c,
                R = r * d,
                RR = R * R
            const x0 = max(2, ceil(X - R)),
                x1 = min(w - 3, floor(X + R)),
                y0 = max(2, ceil(Y - R)),
                y1 = min(w - 3, floor(Y + R))
            for (let j = y0; j <= y1; j++) {
                const n = j * w,
                    F = RR - (j - Y) ** 2
                for (let k = x0; k <= x1; k++) {
                    const f = F - (k - X) ** 2
                    if (f <= 0) continue
                    const i = n + k,
                        m = z + sqrt(f) / d
                    if (m > depth[i]) {
                        depth[i] = m
                        kind[i] = id
                    }
                }
            }
        })
    }
    function coronary(points: Vein[], warp: Warp, boost = 1) {
        const path = points.map<Vessel>(([x, y, r]) => {
            const [u, v] = warp(x, y)
            return [u, v, 0, r * boost]
        })
        samples(path, 0.29, (x, y, _z, r) => {
            const X = x * d + c,
                Y = y * d + c,
                R = max(0.62, r * d),
                ir = 1 / (R * R)
            const x0 = max(2, ceil(X - 1.6 * R)),
                x1 = min(w - 3, floor(X + 1.6 * R)),
                y0 = max(2, ceil(Y - 1.6 * R)),
                y1 = min(w - 3, floor(Y + 1.6 * R))
            for (let j = y0; j <= y1; j++) {
                const row = j * w,
                    F = (j - Y) ** 2 * ir
                for (let k = x0; k <= x1; k++) {
                    const n = row + k,
                        q = F + (k - X) ** 2 * ir
                    if (q > 2.56 || !kind[n]) continue
                    const h = r * max(0, 1 - q * 0.66) ** 2
                    if (h > veins[n]) veins[n] = h
                    const dark = max(0, 1 - abs(q - 0.94) * 0.8) * min(1, r * 0.88)
                    if (dark > sheath[n]) sheath[n] = dark
                }
            }
        })
    }
    // A continuous taper from the broad base to the lower, off-axis apex.
    const wall = [
        [-33, -7, 0, 0],
        [-30, -6, 19, 10],
        [-24, -4, 30, 18],
        [-13, -2, 40, 27],
        [0, -1, 44, 32],
        [13, 1, 44.5, 35],
        [27, 6, 40, 34],
        [41, 11, 34, 29],
        [52, 17, 26, 23],
        [61, 22, 18, 16],
        [67, 26, 11, 10],
        [70.5, 29, 6, 5],
        [72, 30, 0, 0],
    ]
    function muscle(pressure: number, energy: number, girth = 1) {
        const shrink = 1 - 0.142 * pressure - 0.18 * (1 - energy)
        const width = girth * (1 - 0.153 * pressure - 0.26 * (1 - energy))
        const move = (y: number) => y * shrink - 4 * pressure + 2 * (1 - energy)
        const bend = (y: number) => pressure * (0.049 * y + 2.5 * sin(y * 0.051))
        const warp: Warp = (x, y) => [x * width + bend(y), move(y)]
        let j = 0
        for (let Y = 0; Y < w; Y++) {
            const y = ((Y - c) / d + 4 * pressure - 2 * (1 - energy)) / shrink
            if (y <= wall[0][0] || y >= 72) continue
            while (wall[j + 1][0] < y) j++
            const S = wall[max(0, j - 1)],
                A = wall[j],
                B = wall[j + 1],
                E = wall[min(j + 2, wall.length - 1)],
                t = (y - A[0]) / (B[0] - A[0])
            const ax = (k: number) => interp(S[k], A[k], B[k], E[k], t)
            const cx = ax(1) * width + bend(y),
                rx = ax(2) * width,
                rz = ax(3) * (1 - 0.235 * pressure - 0.24 * (1 - energy))
            const x0 = ceil(c + d * (cx - rx)),
                x1 = floor(c + d * (cx + rx))
            const seam = 7 + 0.29 * y + 2.5 * sin(y * 0.12),
                base = 14.5 + 3 * sin((y + 6) * 0.034)
            for (let X = x0; X <= x1; X++) {
                const i = Y * w + X,
                    x = (X - c) / d,
                    local = (x - cx) / rx
                const bulge = sqrt(max(0, 1 - local * local))
                const dx = x - (seam * width + bend(y))
                const div = 0.12 * exp((-dx * dx) / 114)
                const m = base + rz * bulge * (1 - div + 0.065 * sin(y * 0.088 + x * 0.09))
                if (m > depth[i]) {
                    depth[i] = m
                    kind[i] = 1
                }
            }
        }
        return warp
    }
    // A single twisted arch feeds a narrow, still smooth ventricle.
    // Leave the long tip and the fork in the feeding tube legible at a glance.
    function young(pressure: number, energy: number) {
        vessel([[-19, -12, 6, 12], [-32, -38, 4, 10], [-31, -53, 3, 5], [-45, -69, -2, 2], [-46, -80, -7, 0]])
        vessel([[19, -8, 7, 10], [14, -37, 15, 12], [-6, -49, 19, 10], [-13, -66, 2, 5], [-5, -82, -6, 0]])
        vessel([[-8, -53, 9, 5], [-19, -58, 7, 4], [-21, -74, -4, 1], [-29, -79, -8, 0]])
        vessel([[-14, 4, 6, 12], [-40, -2, 6, 7], [-51, 8, 2, 4], [-67, 16, -7, 0]], 4)
        lobe(-23, -16, 13, 16, 19, 18, -0.28, 2, 4)
        lobe(17, -18, 14, 15, 15, 15, 0.3, 2, 3)
        const warp = muscle(pressure, energy, 0.83)
        vessel([[-20, -9, 30, 7], [-10, -28, 34, 10], [11, -37, 29, 8], [26, -48, 11, 5], [44, -50, -2, 2], [57, -63, -8, 0]], 4)
        coronary([[-17, -12, 1], [-8, -5, 2.4], [-4, 9, 1.9], [9, 20, 1.5], [15, 37, 1.1], [27, 50, 0.1]], warp)
        coronary([[-3, 8, 1.6], [-17, 16, 1.1], [-22, 30, 0.1]], warp)
        coronary([[-6, -4, 1.6], [9, -9, 1.3], [26, -3, 0.2]], warp)
    }

    // The outer roots curl behind the chambers. A much finer strand
    // winds over each large trunk, then splits away from its tip.
    function mantle(warp: Warp) {
        function root(route: Vessel[]) {
            vessel(route, 4)
            vessel(route.map<Vessel>(([x, y, z, radius], i) => {
                const twist = 1.94 * i + route[0][0]
                const reach = 0.63 * radius + i
                return [x + reach * cos(twist), y + reach * sin(twist), z + radius * 0.77, radius * 0.28]
            }))
        }
        root([[-32, -11, 6, 15], [-55, -21, 8, 10], [-61, -45, 6, 6], [-76, -53, 1, 3], [-81, -69, -7, 0]])
        vessel([[-56, -32, 7, 6], [-72, -28, 5, 4], [-85, -37, 1, 2], [-92, -36, -8, 0]], 4)
        root([[11, -42, 10, 14], [31, -60, 18, 9], [31, -76, 11, 5], [47, -88, 0, 2], [62, -88, -8, 0]])
        vessel([[31, -65, 11, 6], [46, -63, 12, 5], [60, -72, 5, 3], [78, -70, -7, 0]])
        root([[35, -18, 8, 15], [55, -26, 13, 9], [72, -25, 6, 5], [89, -41, -5, 1], [95, -44, -8, 0]])
        vessel([[61, -25, 5, 6], [72, -12, 7, 4], [88, -9, 2, 2], [96, 1, -7, 0]], 4)
        root([[-26, 4, 12, 13], [-53, 20, 13, 9], [-63, 42, 6, 5], [-81, 50, -1, 2], [-89, 63, -7, 0]])
        vessel([[-58, 28, 8, 6], [-76, 26, 4, 3], [-91, 42, -7, 0]], 4)
        root([[29, 9, 12, 16], [53, 13, 9, 9], [68, 34, 5, 5], [84, 40, 1, 3], [92, 53, -7, 0]])
        vessel([[61, 22, 6, 6], [75, 16, 7, 4], [83, 4, -1, 2], [95, 0, -8, 0]])
        root([[28, 48, 7, 8], [51, 54, 9, 6], [55, 69, 2, 4], [71, 80, -7, 0]])
        root([[1, 34, 12, 10], [-24, 46, 8, 7], [-30, 63, 5, 4], [-49, 71, -2, 2], [-56, 87, -8, 0]])
        vessel([[-27, 51, 7, 5], [-16, 71, 4, 3], [-23, 87, -6, 0]], 4)
        root([[-4, -48, 13, 12], [-21, -59, 18, 9], [-39, -61, 14, 7], [-47, -77, 6, 4], [-64, -86, -7, 0]])
        vessel([[-23, -60, 16, 7], [-26, -77, 9, 4], [-16, -94, -5, 1], [-17, -97, -8, 0]])
        root([[-35, -16, 19, 9], [-46, -2, 21, 8], [-56, 2, 12, 6], [-74, -6, 5, 4], [-91, 1, -6, 0]])
        root([[12, -19, 20, 10], [31, -33, 26, 9], [48, -34, 19, 6], [61, -49, 12, 4], [77, -51, 2, 2], [92, -62, -8, 0]])
        coronary([[36, -19, 0.3], [25, -10, 3.2], [15, 11, 4.2], [0, 20, 3.7], [-18, 23, 2.8], [-30, 39, 0.3]], warp)
        coronary([[-17, 23, 2.8], [-5, 37, 2.6], [12, 42, 2.2], [25, 58, 0.2]], warp)
        coronary([[17, 8, 2.8], [26, 19, 2.1], [37, 31, 1.7], [39, 45, 0.4]], warp)
        coronary([[-35, -6, 0.4], [-30, 2, 3.1], [-16, 6, 2.6], [-5, 16, 2], [7, 21, 0.4]], warp)
    }

    // The buds sit on the outside of the left atrium. Each gets two
    // vascular arcs following its own tilted surface.
    function brood(pulse: number) {
        function bud(x: number, y: number, z: number, r: number, tilt: number) {
            vessel([[x * 0.46, y * 0.49, 5, r * 0.5], [x * 0.87, y * 0.91, z * 0.46, r * 0.33], [x, y, z, 1]])
            lobe(x, y, z, r * 0.84 * pulse, r * 1.14, r * 0.95, tilt, 5, 1.6)
            for (const dir of [-1, 1]) {
                const arc: Vessel[] = []
                for (let i = 0; i <= 8; i++) {
                    const t = i / 8, a = t * Math.PI
                    const u = sin(a) * dir * 0.75 * r, v = cos(a) * 1.13 * r
                    arc.push([x + cos(tilt) * u - sin(tilt) * v, y + sin(tilt) * u + cos(tilt) * v, z + sin(a) * 0.48 * r, (1 - 0.6 * t) * r * 0.16])
                }
                vessel(arc, 4)
            }
        }
        bud(-66, -15, 7, 18, -0.66)
        bud(-66, 22, 10, 23, -0.31)
        bud(-38, 48, 9, 19, 0.42)
        bud(-38, 13, 30, 18, -0.18)
        vessel([[-27, -15, 28, 8], [-46, -44, 20, 7], [-72, -52, 8, 4], [-91, -34, 5, 2], [-99, -28, 1, 0]])
        vessel([[-25, 16, 34, 6], [-47, 42, 27, 4], [-68, 47, 19, 4], [-96, 38, 12, 2], [-105, 54, 1, 0]])
    }

    // Long, swept-back feelers from the aortic arch fan out to sea.
    function feelers(pulse: number) {
        for (let i = 0; i < 4; i++) {
            const y = i * 27 - 43
            vessel([[4, y * 0.54, 18, 9], [36, y * 0.74, 25, 9], [72, y - 14, 17, 9 - i], [94, y - 30, 7, 5], [111 - i * 3, y - 62, 4, 0]], 6, pulse)
            vessel([[9, y * 0.73, 31, 5], [44, y * 0.88, 29, 5], [76, y - 11, 19, 3], [105, y - 16, 1, 1], [116, y - 23, -2, 0]], 4)
        }
        vessel([[1, -18, 14, 8], [32, -56, 21, 11], [62, -76, 5, 6], [82, -103, 1, 0]], 6)
    }

    // Paired arteries and their forks. The lit strands are raised over
    // the older feelers so they remain visible at map scale.
    function arteries(pulse: number) {
        for (const s of [-1, 1]) {
            for (let i = 0; i < 3; i++) {
                const y = (i - 1) * 43 - 8 * s
                vessel([[s * 17, i * 16 - 27, 24, 10], [s * 47, y * 0.55, 30, 10], [s * 71, y * 0.82, 22, 7], [s * 98, y * 1.38, 3, 3], [s * 118, y * 1.19, 0, 0]], 7, pulse)
                vessel([[s * 57, y * 0.64, 24, 3.5], [s * 76, y * 0.6 - 14, 18, 2.8], [s * 95, y - 19, 4, 1.3], [s * 111, y - 29, 1, 0]], 7)
                vessel([[s * 66, y * 0.7, 15, 4], [s * 87, y * 0.67 + 12, 14, 2.7], [s * 114, y + 22, 0, 0]], 4)
            }
            vessel([[s * 21, -22, 7, 9], [s * 38, -45, 9, 9], [s * 47, -67, 14, 6], [s * 75, -74, 6, 3], [s * 91, -94, 1, 0]], 7)
            vessel([[s * 24, 9, 42, 4], [s * 57, 34, 30, 6], [s * 75, 58, 21, 4], [s * 83, 78, 7, 2.3], [s * 109, 88, 0, 0]], 7)
        }
    }

    // The last crown splays into unequal hooked spikes above the arch.
    function crown(pulse: number) {
        for (let i = 0; i < 9; i++) {
            const a = i / 8 * 2.7 - 1.35, x = sin(a), y = -cos(a), reach = 116 - (i % 2) * 18
            vessel([[x * 22, y * 14, 13, 9], [x * 47, y * 51, 4, 13], [x * 76, y * 77, 3, 7], [x * reach * 0.9, y * reach * 0.89, -2, 3.2], [x * reach + 7 * cos(a), y * reach + sin(a) * 6, 2, 0]], 4)
            vessel([[x * 35, y * 32, 19, 5], [x * 53, y * 57, 17, 5], [x * 78, y * 78, 10, 3], [x * reach * 0.94, y * reach * 0.92, 0, 0]], 5)
        }
        for (const s of [-1, 1]) {
            vessel([[s * 11, -18, 19, 13], [s * 36, -52, 18, 12], [s * 32, -81, 11, 6], [s * 41, -108, 6, 0]], 5)
            vessel([[s * 32, 0, 7, 13], [s * 67, -11, 22, 9], [s * 93, -23, 12, 6], [s * 117, -47, -3, 0]], 3)
            vessel([[s * 21, -10, 20, 9], [s * 56, -29, 26, 15], [s * 76, -60, 19, 11], [s * 72, -89, 8, 5], [s * 85, -114, 2, 0]], 3, pulse)
            vessel([[s * 13, 17, 35, 11], [s * 46, 4, 31, 9], [s * 68, -19, 22, 5], [s * 77, -54, 23, 0]], 5)
            for (let j = 0; j < 4; j++) {
                const y = j * 18 + 35
                vessel([[s * 32, 6, 11, 9], [s * 62, 18, 9, 8], [s * 79, y * 0.75, 11, 7], [s * (86 - j * 12), y, 1, 2.4], [s * (113 - j * 11), y + 18, -1, 0]], j % 2 ? 4 : 3)
            }
            vessel([[s * 21, 26, 14, 12], [s * 48, 56, 17, 9], [s * 37, 82, 8, 8], [s * 15, 101, 2, 3], [s * 9, 117, 1, 0]], 4)
        }
        vessel([[-32, 24, 34, 4], [0, -9, 41, 4], [4, -42, 33, 8], [-3, -78, 14, 6], [0, -115, -3, 0]], 5)
    }

    function pose(phase: number, energy: number, level: number) {
        depth.fill(-20)
        kind.fill(0)
        veins.fill(0)
        sheath.fill(0)
        const F = phase
        const beat = (c: number, w: number) => exp(-(((F - c) / w) ** 2))
        const A = (beat(0.062, 0.052) + beat(1.062, 0.052)) * (0.46 + 0.54 * energy)
        const V = (beat(0.2, 0.104) + 0.24 * beat(0.36, 0.091)) * (0.24 + 0.76 * energy * energy)
        if (level <= 1) return young(V, energy)
        const surge = beat(0.268, 0.099) * energy
        const H = 1 + 0.1 * surge - 0.04 * V
        const lift = 2.9 * V - 1.6 * A
        // The vena cava and three branches of the aortic arch taper into the surrounding mass.
        vessel(
            [
                [-38, -10, 11, 14],
                [-39, -34, 11, 10],
                [-39, -50, 10, 9.2],
                [-43, -62, 3, 6.1],
                [-51, -66, -1, 3],
                [-58, -76, -4, 1.15],
                [-69, -80, -10, 0],
            ],
            4
        )
        vessel(
            [
                [25, -15, 6, 9],
                [26, -42, 7, 11],
                [15, -53, 8, 12],
                [0, -58 - lift, 13, 13],
                [-13, -49 - lift, 20, 12],
                [-14, -32, 23, 12],
                [-5, -14, 22, 10],
            ],
            3,
            H
        )
        vessel(
            [
                [-10, -51, 13, 5.9],
                [-13, -64, 10, 5.4],
                [-19, -71, 5, 4.2],
                [-29, -80, 1, 2],
                [-28, -91, -7, 0.15],
            ],
            3,
            H
        )
        vessel(
            [
                [1, -56, 10, 4.6],
                [0, -68, 12, 4.1],
                [2, -79, 6, 2.8],
                [13, -90, -4, 0.06],
            ],
            3,
            H
        )
        vessel(
            [
                [12, -51, 9, 4.9],
                [13, -62, 12, 4.7],
                [19, -68, 8, 3.8],
                [34, -71, -1, 2.4],
                [43, -80, -4, 0.04],
            ],
            3,
            H
        )
        vessel(
            [
                [-27, -17, 2, 10],
                [-44, 0, 6, 12],
                [-57, 14, 2, 6],
                [-73, 25, -2, 3],
                [-83, 45, -8, 0.1],
            ],
            4
        )
        vessel(
            [
                [20, -23, 10, 7],
                [44, -27, 4, 7],
                [58, -32, 1, 4],
                [76, -41, -3, 1.3],
                [81, -50, -6, 0],
            ],
            4
        )
        lobe(-33, -10, -1, 18, 26, 19, 0.14, 2, 3)
        lobe(27, -19, 8, 17, 18, 14, -0.2, 2, 3)
        const warp = muscle(V, energy)
        // Pulmonary trunk crosses the aorta in front, then divides behind the left atrium.
        vessel(
            [
                [-9, -12 - 3 * V, 32, 8.5],
                [1, -28 - lift, 35, 10.8],
                [10, -40 - lift, 30, 10.4],
                [25, -46, 24, 8.7],
                [41, -44, 16, 7.5],
                [53, -46, 3, 4.8],
                [60, -51, 1, 3.8],
                [73, -55, -2, 1.5],
                [87, -52, -8, 0.17],
            ],
            4,
            1 + surge * 0.11
        )
        vessel(
            [
                [18, -43, 24, 5],
                [31, -41, 18, 6.5],
                [49, -40, 9, 5],
                [58, -44, 0, 2.9],
                [80, -37, -5, 0.05],
            ],
            4,
            H
        )
        lobe(-36 + 2 * A, -12 - lift, 14, 16 * (1 - 0.18 * A), 25 * (1 - 0.1 * A), 16, 0.22, 2, 4.5)
        lobe(-28, -22 - lift, 23, 17 * (1 - 0.15 * A), 12 * (1 - 0.17 * A), 12, 0.13 - 0.13 * A, 2, 5)
        lobe(-18, -23 - lift, 25, 9.2, 6 * (1 - 0.12 * A), 10, -0.35, 2, 4)
        lobe(26 - 1.5 * A, -22 - lift, 23, 15 * (1 - 0.18 * A), 12 * (1 - 0.17 * A), 11, -0.28 + 0.18 * A, 2, 4)
        lobe(17 - 1.5 * A, -23 - lift, 28, 8 * (1 - 0.11 * A), 9, 7, 0.14, 2, 4)
        vessel(
            [
                [-36, -52, 3, 4.2],
                [-36, -63, 2, 3.8],
                [-44, -74, 1, 2.1],
                [-56, -79, -4, 0.71],
                [-56, -91, -6, 0],
            ],
            4
        )
        vessel(
            [
                [27, -46, 4, 5.3],
                [45, -53, 7, 5.2],
                [51, -65, 3, 3.4],
                [69, -79, -3, 0.92],
                [82, -87, -7, 0],
            ],
            3
        )
        vessel(
            [
                [-9, -56, 6, 3],
                [-7, -70, 3, 2.6],
                [-17, -83, -2, 2.2],
                [-12, -94, -7, 0],
            ],
            3
        )
        // Anastomoses run into the outer mat at several depths instead of ending in cut pipes.
        vessel(
            [
                [-36, -19, 8, 7],
                [-50, -24, 7, 5],
                [-58, -34, 3, 3.8],
                [-62, -49, 1, 1.8],
                [-75, -62, -6, 0.12],
            ],
            4
        )
        vessel(
            [
                [29, -5, 9, 7],
                [42, 0, 9, 5.1],
                [55, -4, 4, 4.2],
                [65, -17, 1, 2.4],
                [83, -19, -9, 0.15],
            ],
            4
        )
        vessel(
            [
                [-24, 22, 10, 6.1],
                [-38 + 3 * V, 27, 6, 4.6],
                [-46, 29, 1, 3.1],
                [-51, 38, -1, 1.1],
                [-61, 44, -7, 0.14],
            ],
            4
        )
        vessel(
            [
                [33, 24, 7, 4.8],
                [45 - 5 * V, 27, 4, 3.9],
                [53, 39, 1, 1.92],
                [63, 53, -7, 0.1],
            ],
            4
        )
        vessel(
            [
                [28, 48 - 6 * V, 9, 5.1],
                [39 - 4 * V, 52 - 4 * V, 8, 3.2],
                [44, 64, 1, 1.28],
                [54, 67, -6, 0.05],
            ],
            4
        )
        vessel(
            [
                [33, 59 - 11 * V, 8, 4],
                [33, 69 - 9 * V, 5, 2.2],
                [40, 79, -0.4, 0.74],
                [50, 84, -7, 0.04],
            ],
            4
        )
        vessel(
            [
                [-9, 40, 5, 3.2],
                [-16, 44 - 4 * V, 3, 2.72],
                [-21, 52, 1, 1.82],
                [-34, 63, -7, 0.12],
            ],
            4
        )
        // Coronary arteries divide over the beating ventricular wall.
        const vas = (p: Vein[], b = 1) => coronary(p, warp, b * (1 + 0.1 * surge))
        vas([
            [13, -21, 0.6],
            [10, -15, 2.5],
            [9, -7, 2.35],
            [13, 3, 2],
            [13, 14, 2.18],
            [18, 23, 1.75],
            [19, 31, 1.63],
            [26, 38, 1.36],
            [25, 47, 1.21],
            [31, 55, 0.8],
            [31, 65, 0.2],
        ])
        vas([
            [9, -14, 1.9],
            [20, -13, 1.7],
            [24, -9, 1.62],
            [37, -3, 1.28],
            [41, 9, 0.36],
        ])
        vas([
            [10, -8, 1.47],
            [4, -1, 1.3],
            [3, 7, 1.05],
            [-7, 21, 0.78],
            [-10, 28, 0.87],
            [-19, 38, 0.22],
        ])
        vas([
            [13, 5, 1.33],
            [20, 5, 1.15],
            [28, 10, 1.05],
            [34, 19, 0.98],
            [41, 26, 0.17],
        ])
        vas([
            [18, 23, 1.25],
            [11, 28, 1],
            [9, 36, 0.94],
            [3, 42, 0.69],
            [-1, 51, 0.1],
        ])
        vas([
            [20, 31, 1.15],
            [25, 29, 0.92],
            [35, 33, 0.88],
            [42, 37, 0.1],
        ])
        vas([
            [25, 45, 1.01],
            [22, 49, 0.97],
            [12, 52, 0.65],
            [9, 60, 0.14],
        ])
        vas([
            [-12, -22, 0.31],
            [-16, -15, 2.3],
            [-22, -12, 2.5],
            [-31, -1, 2.31],
            [-40, 3, 1.69],
            [-43, 11, 0.42],
        ])
        vas([
            [-27, -6, 1.7],
            [-26, 4, 1.5],
            [-21, 12, 1.31],
            [-20, 21, 1],
            [-15, 26, 0.86],
            [-13, 39, 0.2],
        ])
        vas([
            [-21, -13, 1.35],
            [-9, -10, 1],
            [-7, -1, 0.89],
            [-3, 5, 0.54],
            [-5, 12, 0.18],
        ])
        vas([
            [-26, 3, 0.97],
            [-31, 12, 0.68],
            [-28, 23, 0.4],
            [-30, 32, 0.16],
        ])
        vas([
            [4, 4, 0.93],
            [-7, 9, 0.85],
            [-14, 16, 0.21],
        ])
        vas([
            [23, -10, 1.07],
            [22, -3, 0.82],
            [25, 4, 0.41],
            [29, 7, 0.13],
        ])
        vas([
            [27, 9, 0.96],
            [33, 8, 0.75],
            [38, 14, 0.34],
            [43, 15, 0.04],
        ])
        vas([
            [17, 24, 0.94],
            [21, 20, 0.78],
            [24, 14, 0.6],
            [24, 10, 0.1],
        ])
        vas([
            [10, 33, 0.86],
            [2, 34, 0.76],
            [-3, 30, 0.33],
            [-6, 31, 0.1],
        ])
        vas([
            [-9, 28, 0.6],
            [-2, 25, 0.5],
            [3, 20, 0.09],
        ])
        vas([
            [22, 49, 0.64],
            [18, 58, 0.53],
            [20, 64, 0.1],
        ])
        vas([
            [35, 18, 0.74],
            [37, 25, 0.81],
            [32, 29, 0.46],
            [30, 35, 0.07],
        ])
        vas([
            [-7, 21, 0.78],
            [-3, 21, 0.68],
            [2, 15, 0.35],
            [9, 16, 0.14],
        ])
        vas([
            [-22, 11, 0.82],
            [-17, 14, 0.62],
            [-16, 22, 0.15],
        ])
        vas([
            [35, 32, 0.69],
            [36, 38, 0.68],
            [33, 44, 0.48],
            [34, 49, 0.16],
        ])
        vas([
            [23, 38, 0.64],
            [18, 39, 0.64],
            [13, 44, 0.37],
            [8, 43, 0.07],
        ])
        vas([
            [-12, -10, 0.81],
            [-15, -4, 0.58],
            [-23, 1, 0.46],
            [-23, 6, 0.1],
        ])
        vas([
            [25, 1, 0.82],
            [29, -3, 0.53],
            [33, -1, 0.27],
            [35, 3, 0.1],
        ])
        vas([
            [12, -9, 1.25],
            [17, 0, 0.92],
            [16, 8, 0.61],
            [21, 13, 0.08],
        ])
        const pulse = 1 + 0.09 * V
        brood(pulse)
        if (level === 3) feelers(pulse)
        if (level >= 4) mantle(warp)
        if (level === 4) arteries(pulse)
        if (level >= 5) crown(pulse)
    }
    function paint(phase: number, energy: number, level = 2) {
        pose(phase, energy, level)
        rgba.fill(0)
        for (let i = 0; i < N; i++) {
            const k = kind[i]
            profile[i] =
                depth[i] +
                (k === 1 || k === 2 ? dermis[i] * (k === 2 ? 1.52 : 1) : ripple[i]) +
                veins[i] -
                0.24 * sheath[i]
        }
        for (let y = 2; y < w - 2; y++)
            for (let x = 2; x < w - 2; x++) {
                const i = y * w + x,
                    k = kind[i]
                if (!k) continue
                const h = profile[i]
                let X = (profile[i - 1] - profile[i + 1]) * d * 0.48,
                    Y = (profile[i - w] - profile[i + w]) * d * 0.48
                const Z = 1 / sqrt(X * X + Y * Y + 1)
                X *= Z
                Y *= Z
                const light = max(0, -X * 0.51 - Y * 0.69 + Z * 0.5)
                const key = max(0, -X * 0.4 - Y * 0.5 + Z * 0.768),
                    side = max(0, X * 0.83 - Y * 0.314 + Z * 0.461)
                const kick = max(0, 0.47 * X + 0.61 * Y + 0.635 * Z)
                const a = p8(min(1, key)),
                    b = p8(min(1, side)),
                    f = p8(min(1, kick))
                let occlusion = 0
                for (const step of [2, 6, 13]) {
                    if (x < step || y < step || x >= w - step || y >= w - step) continue
                    const n = step * w
                    occlusion +=
                        max(0, (profile[i - step] + profile[i + step] - 2 * h) / step) +
                        max(0, (profile[i - n] + profile[i + n] - 2 * h) / step)
                }
                const occ = max(0.068, 1 / (1 + occlusion * 0.41))
                const flesh = k === 1 || k === 2,
                    accent = k === 3
                const edge = (1 - Z) * (1 - Z),
                    strand = clamp(veins[i] * 1.3)
                const W = max(0, 1 - abs(Y + 0.28 * X + 0.54) * 11) * clamp((0.36 - X) * 1.6)
                const softbox = p8(max(0, 1 - abs(Y * 0.95 + 0.31 * X - 0.22) * 1.84)) * clamp((-X - 0.32) * 3.1)
                const highlight =
                    212 * a * a * a * a * a * a +
                    26 * a +
                    63 * b * b +
                    99 * b * b * b * b * b +
                    40 * f * f * f +
                    82 * W +
                    145 * softbox +
                    edge * (28 + 59 * light)
                const tone = (flesh ? 1 : accent ? 0.68 : 0.46) * (1 - strand * 0.9)
                const surface = 6.5 + 22 * light + 7 * small[i] + 6 * dermis[i]
                const spec = highlight * (0.9 + 0.43 * small[i] + 0.16 * strand) * (0.38 + 0.62 * energy)
                const violet = light * 8 + 27 * b + edge * 21 + 9 * f + 3 * strand
                const t = i * 4,
                    shade = occ * (0.56 + 0.44 * energy) * (0.86 + 0.14 * tone)
                rgba[t] = (spec * 0.94 + surface * tone * 1.14 + violet * 0.58 + 1.5) * shade
                rgba[t + 1] = (spec * 0.9 + surface * tone * 0.41 + violet * 0.47 + 1.5) * shade
                rgba[t + 2] = (spec * 0.98 + surface * tone * 0.76 + violet * 1.36 + 3) * shade
                if (k === 5 || k === 6 || k === 7) {
                    const gloss = (0.32 + 0.68 * light) * shade
                    rgba[t] += (k === 5 ? (level >= 5 ? 84 : 45) : 26) * gloss
                    rgba[t + 1] += (k === 7 ? 43 : 6) * gloss
                    rgba[t + 2] += (k === 7 ? 92 : 46) * gloss
                }
                rgba[t + 3] = 255 * clamp((h + 9) / 12)
            }
        g.putImageData(im, 0, 0)
        return canvas
    }
    return {paint, span}
}

// The globe and its unlock previews share the very same five reliefs.
// Never run the height-field painter on a tap or an energy change.
let reliefs: HTMLCanvasElement | undefined
export function heartAtlas() {
    if (reliefs) return reliefs
    const side = 224
    const {paint} = heartAnatomy(side / span)
    const atlas = document.createElement("canvas")
    atlas.width = side * 5
    atlas.height = side
    const context = atlas.getContext("2d")!
    for (let i = 0; i < 5; i++) context.drawImage(paint(0.5, 1, i + 1), i * side, 0)
    reliefs = atlas
    return reliefs
}

// One shared strip, even when many hearts are exposed. Draw digits once
// so a strike only updates the existing point attribute on the GPU.
export function heartDigits() {
    const canvas = document.createElement("canvas")
    canvas.width = 40 * 10
    canvas.height = 64
    const g = canvas.getContext("2d")!
    g.fillStyle = "white"
    g.textAlign = "center"
    g.font = "bold 56px sans-serif"
    for (let i = 0; i < 10; i++) g.fillText(String(i), 40 * i + 20, 52)
    return canvas
}
