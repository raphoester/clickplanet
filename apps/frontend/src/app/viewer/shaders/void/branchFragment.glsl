varying vec4 vCord;
varying float vPhase;
uniform float scale;
void main() {
    float x = vCord.x;
    float t = vCord.y;
    float width = vCord.z;
    if (width < 0.0001) discard;
    float rounded = sqrt(max(0.0, 1.0 - x * x));
    float cover = clamp(width * scale * 1.8, 0.0, 1.0) * smoothstep(0.0, 0.6, rounded);
    // Five twisting fibres fuse into the main vessel. The narrower cords
    // have a single backbone, with black valleys between the highlights.
    float fold = sin(11.9 * x + 1.38 * sin(7.5 * t + vPhase + 2.0 * x) + vPhase + 0.23 * cos(15.1 * t + 5.3 * x));
    float ribs = smoothstep(-0.6, 1.0, fold) * rounded;
    float bundle = width * rounded * (vCord.w < 0.5 ? 2.36 : 3.55);
    float strand = width * (vCord.w < 0.5 ? ribs * 1.37 : pow(rounded, 4.0) * 1.32);
    // Trunks are relief on the membrane, never a bridge across a cut.
    gl_FragColor = vec4(0.0, bundle, strand, vCord.w < 1.5 ? 0.0 : cover);
}
