// The sign of tissue.x carries exposure. Negative y is a heart's energy
// fraction, positive y is a bud's progress. Negative z is the supplying
// heart on tissue and a contraction signal in the organ buffer.
#ifdef TISSUE
uniform float inspected;
#endif
attribute vec4 tissue;
#ifndef STRAND
attribute vec4 growth;
attribute float wound;
#endif
uniform float pointSize;
uniform float pixelRatio;
uniform float time;
uniform float motion;
uniform float ratio;
uniform float scale;
uniform float retractionSeconds;
#ifdef ORGAN
uniform vec4 departure;
uniform vec3 donor;
uniform vec2 pixel;
attribute vec3 centre;
attribute float maturity;
varying vec2 vPoint;
varying vec2 vHeart;
#endif
varying vec4 vCell;
varying float vSize;
varying float vBeat;
varying float vDamage;
varying float vGrowth;
varying vec2 vFacing;
varying vec2 vPull;

void main() {
    #ifdef ORGAN
        vec3 tile = centre;
    #else
        vec3 tile = position;
    #endif
    vec3 n = normalize(tile);
    float facing = (normalMatrix * n).z;
    float progress = 1.0;
    float formed = 1.0;
    vDamage = 0.0;
    vPull = vec2(0.0);
    #ifndef STRAND
        float age = motion > 0.0 ? time - growth.w : 10.0;
        if (tissue.x == 0.0) {
            // The freed tile is pulled into its supplying neighbour. A
            // disconnected organ has no anchor and implodes in place.
            vec2 pull = (normalMatrix * (growth.xyz - tile)).xy;
            vPull = pull / max(length(pull), 0.00001);
            // Detached pieces crumple at different rates on a mass kill.
            float speed = length(vPull) < 0.5 ? 1.04 + 0.17 * sin(tissue.w * 7.0) : 1.0;
            float t = clamp(age * speed / retractionSeconds, 0.0, 1.0);
            progress = 1.0 - smoothstep(0.035, 0.83, t);
            formed = smoothstep(0.24, 0.92, growth.w - wound);
            float reach = formed * (1.0 - 0.83 * smoothstep(0.12, 0.85, t));
            n = normalize(mix(growth.xyz, n, reach));
            vDamage = 0.82 * sin(3.14159 * pow(t, 0.65));
        } else {
            progress = smoothstep(0.24, 0.92, age);
            vDamage = motion * (1.0 - smoothstep(0.0, 0.27, time - wound));
            if (progress < 1.0) n = normalize(mix(growth.xyz, n, progress));
        }
    #endif
    #ifdef MARK
        // The same pass highlights a sheltered nest and its gestation.
        // On exposed tissue the ordinary hit marks always take priority.
        if (tissue.x == 0.0 || (tissue.x < 0.0 && tissue.y <= 0.0) ||
            tissue.y < 0.0 || pointSize < 8.0 * pixelRatio) facing = -1.0;
    #endif
    if (facing < 0.0 || progress * formed < 0.001) {
        gl_Position = vec4(3.0, 3.0, 3.0, 1.0);
        gl_PointSize = 1.0;
        return;
    }
    gl_Position = projectionMatrix * modelViewMatrix * vec4(n, 1.0);
    vFacing = (normalMatrix * n).xy;
    vGrowth = progress;
    progress *= formed;
    vCell = tissue;
    #ifdef TISSUE
        // Compare IDs once per point, before interpolation. Never light
        // a retraction, even when its old supplier is still selected.
        if (tissue.z < 0.0) {
            vCell.z = 0.0;
            if (tissue.x != 0.0 && inspected > 0.0) {
                if (-tissue.z == inspected) vCell.z = -1.0;
            }
        }
    #endif
    float t = motion * time * 4.18879;
    vBeat = pow(max(0.0, sin(t - tissue.w)), 4.0);
    vSize = max(pointSize, 1.2 * pixelRatio);
    #ifdef ORGAN
        // The atria contract first, then the ventricle. Tired hearts keep
        // the tempo. Reduced motion shows the same relaxed pose everywhere.
        float energy = clamp(-tissue.y, 0.0, 1.0);
        float force = motion * mix(0.42, 1.0, energy);
        vBeat *= force;
        float stage = floor(maturity);
        vHeart = vec2(stage, force * pow(max(0.0, sin(t - tissue.w + 0.93)), 12.0));
        float size = 2.36 + 0.39 * stage + 0.53 * fract(maturity);
        // Exposed targets and their labels stay on their own tile.
        float minimum = 14.0 + 1.9 * stage;
        if (tissue.x >= 0.0) {
            size = 1.24;
            minimum = 13.0;
        } else if (tissue.z < 0.0) {
            size *= 1.0 - 0.18 * vBeat;
        }
        if (departure.w > 0.0 && distance(tile, departure.xyz) < 0.00001 && tissue.x < 0.0) {
            vCell.z = -2.0;
            // The spore leaves. Its parent remains at the same site.
            size *= 1.0 + departure.w * (0.04 + 0.10 * vBeat);
        }
        if (distance(tile, donor) < 0.00001 && tissue.x < 0.0) vCell.z = 1.0;
        float diameter = progress * max(minimum * pixelRatio, pointSize * size);
        // A small fixed lean breaks up repeated silhouettes in a colony.
        // Keep the exposed counter upright.
        float lean = tissue.x < 0.0 ? 0.19 * cos(tissue.w * 1.7) : 0.0;
        vec2 corner = mat2(cos(lean), sin(lean), -sin(lean), cos(lean)) * position.xy;
        gl_Position.xy += corner * pixel * ratio * diameter;
        vPoint = vec2(position.x, -position.y);
    #elif defined(STRAND)
        gl_PointSize = max(1.7 * pixelRatio * ratio, scale * (0.35 + 0.08 * vBeat));
    #elif defined(MARK)
        gl_PointSize = tissue.x < 0.0
            ? clamp(pointSize * 0.82, 10.0 * pixelRatio, 50.0 * pixelRatio)
            : clamp(pointSize * 0.41, 7.0 * pixelRatio, 22.0 * pixelRatio) * (1.0 + 0.20 * vDamage);
    #else
        gl_PointSize = max(1.8 * pixelRatio * ratio, scale * 1.42) * (0.41 + 0.59 * progress);
    #endif
}
