uniform float time;
uniform float motion;
uniform bool remote;
varying vec4 vLine;

void main() {
    if (vLine.z <= 0.0) discard;
    float t = vLine.x;
    float y = vLine.y;
    float clock = time * motion;
    // Bright beads run from donor to receiver. Reduced motion retains
    // the same vein and its resting highlights without moving the beads.
    float phase = fract(t * vLine.w - clock * 1.55);
    float pulse = 1.0 - smoothstep(0.0, 0.24, abs(phase - 0.5));
    float d = abs(y);
    float core = 0.32;
    if (remote) {
        // A muscular cord wrapped in two fine, winding filaments.
        float strand = 0.64 * sin(t * vLine.w * 9.0 - clock * 2.3);
        d = min(d, 0.19 + 1.7 * abs(abs(y) - abs(strand)));
        core = 0.32 + 0.05 * sin(t * vLine.w * 13.0);
    }
    float ridge = 1.0 - smoothstep(0.0, 0.15, abs(d - 0.13));
    float edge = 1.0 - smoothstep(core, core + 0.16, d);
    vec3 gleam = remote ? vec3(0.98, 0.40, 0.89) : vec3(0.71, 0.53, 1.0);
    vec3 ink = mix(vec3(0.06, 0.009, 0.10), gleam, 0.27 + 0.65 * ridge);
    float spark = pulse * (1.0 - smoothstep(0.0, core + 0.18, d));
    vec3 color = mix(gleam, ink, edge) + spark * vec3(0.94, 0.81, 0.99);
    float glow = (0.28 + 0.35 * pulse) * (1.0 - smoothstep(0.16, 0.87, d));
    gl_FragColor = vec4(color, max(edge, glow) * smoothstep(0.0, 0.06, vLine.z));
}
