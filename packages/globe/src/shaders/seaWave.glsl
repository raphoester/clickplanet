// A wave rides its bomb's slot: MAX_BLASTS, time, blasts and motion are tileEffects.glsl's, its reach above 0.
uniform float waveReaches[MAX_BLASTS];
// Radians a second: WAVE_SPEED tile spacings of the board.
uniform float waveSpeed;

const float WAVE_FALL = 0.8;
const vec3 WAVE_WATER = vec3(0.31, 0.82, 1.0);
const vec3 WAVE_FOAM = vec3(0.91, 0.98, 1.0);

// The sea under a wave: a crest of foam running out to its reach, the water behind it lighter for a moment.
vec3 washed(vec3 sea, vec3 ground) {
    float foam = 0.0;
    float wet = 0.0;
    for (int i = 0; i < MAX_BLASTS; i++) {
        float reach = waveReaches[i];
        if (reach <= 0.0) continue;

        float t = time - blasts[i].w - WAVE_FALL;
        if (t < 0.0) continue;

        float d = acos(clamp(dot(ground, blasts[i].xyz), -1.0, 1.0));
        if (d > reach) continue;

        float since = t - motion * d / waveSpeed;
        if (since < 0.0) continue;

        float edge = 1.0 - smoothstep(0.85, 1.0, d / reach);
        foam = max(foam, motion * exp(-since * 9.0) * edge);
        wet = max(wet, exp(-since * 1.4) * edge);
    }
    return mix(mix(sea, WAVE_WATER, wet * 0.45), WAVE_FOAM, foam * 0.85);
}
