uniform float opacity;
uniform bool forecast;
uniform float convoy;
varying vec4 vTrail;
varying float vFacing;

void main() {
    if (vFacing < 0.0) discard;
    if (vTrail.z > 2.5) {
        if (!forecast) discard;
        vec2 p = vTrail.xy;
        float r = length(p);
        float petal = 0.55 + 0.14 * cos(max(convoy, 3.0) * atan(p.y, p.x + 0.0001));
        float mark = 1.0 - smoothstep(0.04, 0.16, abs(r - petal));
        float halo = 1.0 - smoothstep(0.1, 0.33, abs(r - petal));
        vec3 colour = mix(vec3(0.08, 0.02, 0.18), vec3(0.97, 0.83, 1.0), mark);
        gl_FragColor = vec4(colour, halo * smoothstep(0.0, 0.07, vFacing));
        return;
    }
    float behind = vTrail.x;
    float y = vTrail.y;
    bool mainCord = vTrail.z == 0.0;
    // Trace the chosen route before lift-off. Fine, broken light ahead of
    // the spore reads differently from the dark, solid strands at sea.
    if (forecast && behind < 0.0) {
        if (!mainCord) discard;
        float dash = smoothstep(0.18, 0.31, fract(-behind / 9.0));
        float trace = (1.0 - smoothstep(0.25, 1.1, abs(y))) * dash;
        float end = 1.0 - smoothstep(0.982, 1.0, vTrail.w);
        gl_FragColor = vec4(0.87, 0.69, 1.0, 0.64 * trace * end * smoothstep(0.0, 0.07, vFacing));
        return;
    }
    float tip = mainCord ? 1.0 - smoothstep(0.0, 1.0, abs(behind - 7.0) / 15.0) : 0.0;
    float radius = mainCord ? 1.7 + 6.7 * tip : 0.62;
    if (convoy > 0.0) {
        // One pulse per traveller on the five existing strands.
        float row = behind - 8.0 - 4.0 * abs(vTrail.z);
        float nearest = convoy > 5.0 ? min(abs(row), abs(row - 17.0)) : abs(row);
        tip = 1.0 - smoothstep(0.0, 7.5, nearest);
        radius = (mainCord ? 1.7 : 0.85) + 3.2 * tip;
    }
    float d = abs(y) - radius;
    float cut = smoothstep(-1.0, 2.0, behind);
    float strand = 1.0 - smoothstep(-0.45, 0.6, d);
    float glow = (0.18 + 0.45 * tip) * exp(-abs(d) * 0.54);
    float glint = exp(-abs(y + radius * 0.55) * 2.1);
    float alpha = max(glow, strand) * cut * opacity * smoothstep(0.0, 0.07, vFacing);
    if (alpha < 0.005) discard;
    vec3 ink = vec3(0.016, 0.004, 0.033) + glint * vec3(0.52, 0.35, 0.82) * (0.47 + tip);
    gl_FragColor = vec4(mix(vec3(0.61, 0.38, 0.95), ink, strand), alpha);
}
