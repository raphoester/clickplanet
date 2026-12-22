uniform float opacity;
varying vec4 vTrail;
varying float vFacing;

void main() {
    if (vFacing < 0.0) discard;
    float behind = vTrail.x;
    float y = vTrail.y;
    bool mainCord = vTrail.z == 0.0;
    float tip = mainCord ? 1.0 - smoothstep(0.0, 1.0, abs(behind - 7.0) / 15.0) : 0.0;
    float radius = mainCord ? 1.7 + 6.7 * tip : 0.62;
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
