uniform vec3 colour;
uniform float opacity;
uniform float edgeAt;
uniform float progress;
// A wave's aim: a faint circle between each two of its depth's bands.
uniform float bands;

varying vec2 vUv;

const float TAU = 6.2831853;

void main() {
    vec2 p = (vUv - 0.5) * 2.0 / edgeAt;
    float r = length(p);

    float edge = exp(-pow((r - 1.0) * 8.0, 2.0));
    float fill = (1.0 - smoothstep(0.8, 1.0, r)) * (0.16 + 0.3 * progress);

    float turn = fract(atan(p.x, p.y) / TAU);
    float charged = progress > 0.0 ? step(turn, progress) * exp(-pow((r - 1.0) * 4.5, 2.0)) : 0.0;

    float band = 0.0;
    for (float k = 1.0; k < 10.0; k++) {
        if (k >= bands) break;
        band = max(band, 0.45 * exp(-pow((r - k / bands) * 30.0, 2.0)));
    }

    vec3 hot = mix(colour, vec3(1.0, 0.92, 0.6), charged);
    float inside = 1.0 - smoothstep(1.35, 1.5, r);
    float alpha = max(max(max(edge, fill), charged), band) * inside * opacity;
    if (alpha < 0.004) discard;

    gl_FragColor = vec4(hot, alpha);
}
