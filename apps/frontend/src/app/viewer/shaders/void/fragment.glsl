uniform sampler2D organ;
uniform sampler2D digits;
uniform float time;
uniform float motion;
uniform float pixelRatio;
varying vec4 vCell;
varying float vSize;
varying float vBeat;
varying float vDamage;
varying float vGrowth;
varying vec2 vFacing;
varying vec2 vPull;

void main() {
    vec2 p = (gl_PointCoord - 0.5) * 2.0;
    float r = length(p);
    if (r > 1.0) discard;

    #ifdef ORGAN
        // A heart shows its remaining energy once exposed.
        bool exposed = vCell.x >= 0.0;
        vec2 uv = exposed ? (p + vec2(0.0, 0.10)) / (0.78 + 0.09 * vBeat) : p;
        uv.x += 0.045 * vBeat * uv.y;
        uv.y *= 1.0 + 0.12 * vBeat;
        uv *= vec2(1.0 + 0.09 * vDamage, 1.0 + 0.16 * vDamage);
        vec4 muscle = texture2D(organ, uv * vec2(0.5, -0.5) + 0.5);
        if (max(abs(uv.x), abs(uv.y)) > 1.0) muscle = vec4(0.0);
        float energy = clamp(-vCell.y, 0.0, 1.0);
        vec3 blood = vec3(0.63, 0.09, 0.38) * (0.14 + 0.42 * energy + vBeat);
        vec3 colour = muscle.rgb * (1.09 + 0.2 * energy + vBeat * 0.42) + blood * (1.0 - r) * 0.28;
        if (vCell.z < 0.0 && !exposed) {
            // Light travels from the rim towards the contracting muscle.
            float phase = fract(motion * time / 1.5 - vCell.w / 6.28318);
            float band = 1.0 - smoothstep(0.0, 0.29, abs(r - 1.18 + 1.5 * phase));
            colour += vec3(0.44, 0.18, 0.53) * (0.14 + band * motion);
            if (vCell.z < -1.0) colour += vec3(0.26, 0.16, 0.53) * (0.65 + band * motion);
        }
        colour += vec3(0.26, 0.085, 0.19) * vDamage;
        gl_FragColor = vec4(colour, muscle.a);
        if (vCell.x > 0.0 && vSize >= 19.0 * pixelRatio) {
            float count = vCell.x >= 100.0 ? 3.0 : (vCell.x >= 10.0 ? 2.0 : 1.0);
            float height = clamp(29.0 * pixelRatio / vSize, 0.31, 0.65);
            vec2 q = (p - vec2(0.0, 0.49)) / height;
            float edge = length(vec2(max(0.0, abs(q.x) - count * 0.31 + 0.20), q.y));
            if (edge < 0.62) {
                float x = q.x * 1.6 + count * 0.5;
                // pow can round a divisor up and render 100 as 190 on mobile GPUs.
                float column = count - floor(x) - 1.0;
                float place = column >= 2.0 ? 100.0 : (column >= 1.0 ? 10.0 : 1.0);
                float digit = mod(floor(vCell.x / place), 10.0);
                // Choose the mip level from continuous label coordinates.
                // Jumping between atlas digits would leave vertical seams.
                vec2 label = vec2(x * 0.1, -q.y);
                vec2 glyph = vec2((digit + fract(x)) * 0.1, 0.5 - q.y);
                float ink = textureGrad(digits, glyph, dFdx(label), dFdy(label)).a;
                if (x < 0.0 || x >= count || abs(q.y) > 0.5) ink = 0.0;
                vec3 ivory = vec3(0.94, 0.89, 1.0);
                vec3 badge = mix(vec3(0.045, 0.012, 0.057), ivory, max(ink, smoothstep(0.49, 0.56, edge)));
                gl_FragColor = mix(gl_FragColor, vec4(badge, 1.0), 1.0 - smoothstep(0.56, 0.62, edge));
            }
        }
    #elif defined(STRAND)
        float height = sqrt(max(0.0, 1.0 - r*r));
        gl_FragColor = vec4(0.0, height * 0.74, height * height * 0.45, smoothstep(0.0, 0.42, height));
    #elif defined(MARK)
        // Slender, uneven cuts in the black skin. Never draw a disc
        // over it. At a distance the cuts merge into a single glint.
        float hits = vSize / pixelRatio < 18.0 ? 1.0 : vCell.x;
        vec2 u = p;
        u.x -= 0.32 * p.y - 0.11 * p.y * p.y;
        float slot = clamp(floor(u.x / 0.49 + 0.5 * hits), 0.0, hits - 1.0);
        float centre = (slot - 0.5 * (hits - 1.0)) * 0.49;
        float y = (u.y - (slot - 1.0) * 0.12) / (0.78 - 0.21 * abs(centre));
        float taper = max(0.0, 1.0 - y*y);
        float d = abs(u.x - centre) - 0.125 * taper;
        float edge = max(0.035, fwidth(d));
        float mark = (1.0 - smoothstep(-edge, edge, d)) * smoothstep(0.0, 0.36, taper);
        float dark = (1.0 - smoothstep(0.0, 0.26, d)) * taper;
        vec3 ice = mix(vec3(0.69, 0.57, 0.88), vec3(0.96, 0.9, 1.0), min(1.0, 0.41 + vBeat * 0.47 + vDamage));
        gl_FragColor = vec4(mix(vec3(0.013, 0.002, 0.037), ice, mark), max(dark, mark) * vGrowth);
    #else
        // Flatten the interior into a sheet. The edge wrinkles and pulls
        // against the living cords. The camera foreshortens the far limb.
        vec2 q = vec2(p.x, -p.y);
        float z = sqrt(max(0.0, 1.0 - dot(vFacing, vFacing)));
        q += vFacing * dot(q, vFacing) / max(0.16, z*(1.0 + z));
        float phase = vCell.w;
        float beat = time * motion * 4.18879;
        // Pull the sheet into uneven longitudinal folds. The pinched
        // edge uncovers the land progressively, with sticky fibres last.
        float crease = 0.0;
        if (vCell.x == 0.0) {
            float pull = 1.0 - vGrowth;
            vec2 across = vec2(-vPull.y, vPull.x);
            float side = dot(q, across);
            float along = dot(q, vPull);
            float tension = 4.0 * vGrowth * pull;
            float ribs = side * 24.0 + 1.2 * sin(5.0 * along + phase + 5.0 * pull);
            if (length(vPull) < 0.5) {
                float a = atan(q.y, q.x + 0.00001);
                ribs = (4.0 + floor(4.0 * fract(phase * 2.7))) * a + 5.0 * length(q)
                    + 1.6 * sin(3.0 * a + phase) + 2.0 * pull;
                q += 0.15 * tension * vec2(sin(phase + q.y * 3.0), cos(phase - q.x * 2.0));
            }
            crease = tension * (sin(ribs + phase) + 0.54 * sin(1.9 * ribs - 4.0 * pull));
            q += across * (side * pull * 1.55 + 0.066 * tension * sin(5.0 * along + phase));
            q /= max(0.08, 1.0 - 0.96 * pull * pull);
        }
        float angle = atan(q.y, q.x + 0.00001);
        float wrinkle = 0.053 * sin(5.0 * angle + phase + 0.46 * sin(beat + phase))
            + 0.038 * cos(9.0 * angle - phase * 7.0 - 0.3 * cos(beat))
            + 0.024 * sin(16.0 * angle + phase * 3.0);
        float edge = length(q) + 0.087 * vDamage + wrinkle * mix(1.55, 1.0, vGrowth)
            + 0.14 * crease + (vCell.z > 0.0 ? 0.085 : 0.0);
        if (edge > 0.91) discard;
        float cover = 1.0 - smoothstep(0.855, 0.91, edge);
        float lift = clamp((0.91 - edge) * 5.2, 0.0, 1.0);
        float bud = max(vCell.y, 0.0) * (1.0 - smoothstep(0.05, 0.41, r));
        gl_FragColor = vec4(lift * (0.57 + vDamage * sin(13.0 * r) * 0.12 - 0.19 * crease),
            bud * (0.8 + 0.16 * vBeat), 0.0, cover);
    #endif
}
