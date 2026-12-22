// One tapered strip on the globe. kind 0 and 1 are attached vessels,
// 2 probes clear ground, 3 grips an arriving cell, 4 snaps a tether
// back to living tissue. A cut reverses probes and grips in place.
attribute vec3 root;
attribute vec3 tip;
attribute vec4 traits;
attribute float cutAt;
uniform float time;
uniform float spacing;
uniform float motion;
uniform float scale;
uniform float retractionSeconds;
varying vec4 vCord;
varying float vPhase;

void main() {
    float kind = traits.x;
    float seed = traits.y;
    bool retract = cutAt >= 0.0;
    float age = motion > 0.0 ? (retract ? cutAt : time) - traits.w : 10.0;
    float pull = clamp((time - cutAt) / retractionSeconds, 0.0, 1.0);
    if (age < 0.0 || (retract && pull >= 1.0) || (kind == 3.0 && age >= 0.85) || (normalMatrix * root).z < -spacing) {
        gl_Position = vec4(3.0, 3.0, 3.0, 1.0);
        return;
    }
    float t = position.x + 0.5;
    float s = seed + time * motion * 2.09;
    float phase = time * motion * 4.18879 - seed;
    float pulse = pow(max(0.0, sin(phase - 2.4 * t)), 4.0);
    float width = traits.z;
    vec3 side = normalize(cross(root, tip));
    float reach = t;
    float offset;
    if (kind > 1.5) {
        // Tips bend before the base. Vary length and curvature independently
        // so the outside of a colony never moves in a uniform wave.
        float extent = 1.0;
        float turn = sin(seed * 23.61);
        float curl = 0.20 * sin(1.5 * s + t * 3.0) + 0.23 * cos(2.7 * seed);
        if (kind < 2.5) {
            extent = 0.72 + 0.28 * fract(seed * 5.19) + 0.11 * sin(s * 1.6) + 0.09 * cos(phase + 2.1);
            extent *= 1.0 - 0.14 * sin(seed + 1.4) * smoothstep(0.65, 1.0, t);
            extent = min(0.939, extent * smoothstep(0.67, 1.07, age));
            width *= smoothstep(0.63, 1.04, age);
            if (retract) {
                // Outer barbs flinch first, each at its own speed.
                float curlIn = smoothstep(0.0, 0.28 + 0.2 * fract(seed * 3.7), pull);
                extent *= 1.0 - curlIn;
                width *= 1.0 - curlIn;
                curl += turn * 0.53 * curlIn;
            }
        } else if (kind > 3.5) {
            // Fibres from the live side cling to the retreating edge,
            // stretch thin, then recoil into their own roots in succession.
            float lag = fract(seed * 8.311);
            float snap = smoothstep(0.31 + 0.30 * lag, 0.79 + 0.21 * lag, pull);
            extent = (1.0 - snap * snap) * (0.91 + 0.16 * fract(seed * 13.2));
            width *= smoothstep(0.0, 0.13, pull) * (1.0 - snap)
                * (1.0 - 0.38 * smoothstep(0.12, 0.56, pull));
            curl += 0.38 * turn * snap;
        } else {
            float progress = clamp(age / 0.85, 0.0, 1.0);
            extent = (1.0 - pow(1.0-progress, 3.7)) * (0.86 + 0.32 * fract(seed * 8.311));
            width *= 1.0 - smoothstep(0.44, 1.0, progress);
            if (retract) {
                float snap = smoothstep(0.0, 0.42 + 0.26 * fract(seed * 3.7), pull);
                extent *= 1.0 - snap;
                width *= 1.0 - snap;
                curl += 0.28 * turn * snap;
            }
        }
        reach = 0.16 + (extent - 0.16) * t;
        offset = (turn * 0.41 * t + sin(t * 3.14159) * curl
            + 0.053 * t * sin(9.0 * t - s * 1.7)) * extent;
        width *= pow(1.012 - t, 1.09) * (1.0 + 0.17 * sin(t * 13.0 + seed + s));
    } else if (kind < 0.5) {
        float wave = pow(max(0.0, sin(time * motion * 4.18879 - 4.5 * t)), 7.0);
        float bend = 0.28 * sin(seed * 4.18) + 0.05 * sin(s);
        offset = sin(3.14159 * t) * (bend + 0.115 * sin(t * 7.0 + seed) + 0.071 * cos(t * 11.0 - s * 0.5));
        width *= (1.0 - t * t) * (1.0 + 0.08 * sin(t * 18.0 + seed) + 0.22 * wave);
    } else {
        float ready = smoothstep(0.63, 1.04, age);
        float bend = 0.235 * sin(seed * 4.18) + 0.046 * sin(s);
        offset = sin(t * 3.14159) * (bend + 0.07 * sin(t * 5.2 + seed) + 0.034 * sin(t * 9.0 - s));
        offset += 0.065 * sin(seed * 13.7) * (t - 0.5);
        width *= ready * (1.0 + 0.08 * sin(t * 17.0 + s) + 0.15 * pulse);
        width *= smoothstep(0.0, 0.25, t) * (1.0 - smoothstep(0.51, 1.0, t));
    }
    float outer = max(0.72 / max(1.0, scale), width);
    vec3 n = normalize(mix(root, tip, reach) + side * spacing * (offset + position.y * outer));
    gl_Position = projectionMatrix * modelViewMatrix * vec4(n, 1.0);
    vCord = vec4(position.y, t, width, kind);
    vPhase = seed + 0.24 * sin(s) + 0.17 * pulse;
}
