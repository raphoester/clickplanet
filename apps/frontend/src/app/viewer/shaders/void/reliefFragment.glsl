// Red is the membrane, green the branching trunks, blue the smaller
// fibres. MAX blending has joined all the geometry before lighting it.
uniform sampler2D relief;
uniform vec2 pixel;
uniform float scale;
uniform float inspected;
varying vec2 vUV;

float heightAt(vec2 uv) {
    vec3 field = texture2D(relief, uv).rgb;
    return dot(field, vec3(0.19, 0.32, 0.12));
}

void main() {
    vec4 field = texture2D(relief, vUV);
    vec2 shift = pixel * clamp(scale * 0.06, 1.0, 8.0);
    float shade = texture2D(relief, vUV + vec2(-0.46, 1.0) * shift).a * 0.33;
    if (field.a < 0.004 && shade < 0.004) discard;
    vec2 sampleStep = pixel * clamp(scale * 0.013, 0.88, 2.4);
    vec2 dx = vec2(sampleStep.x, 0.0);
    vec2 dy = vec2(0.0, sampleStep.y);
    vec2 slope = vec2(heightAt(vUV - dx) - heightAt(vUV + dx), heightAt(vUV - dy) - heightAt(vUV + dy));
    vec3 n = normalize(vec3(slope * min(74.0, scale) * 0.51, 1.0));
    // Two narrow softboxes catch the crests. Keep the valleys ink black.
    float key = max(dot(n, vec3(-0.54, 0.68, 0.50)), 0.0);
    float fill = max(dot(n, vec3(0.79, 0.44, 0.43)), 0.0);
    float rim = max(dot(n, vec3(-0.41, -0.78, 0.46)), 0.0);
    float strip = max(0.0, 1.0 - abs(n.y - 0.62 - n.x * 0.24) * 7.8) * max(0.0, n.z - 0.25);
    float sheen = 0.53 * pow(key, 26.0) + 0.10 * pow(key, 6.0) + strip * 0.32 + 0.13 * pow(rim, 12.0);
    float plum = pow(fill, 14.0) * 0.4 + 0.085 * pow(1.0 - n.z, 3.0);
    float structure = 0.49 + 0.57 * smoothstep(0.0, 0.34, field.g + field.b);
    vec3 highlights = vec3(0.87, 0.8, 1.03) * sheen + vec3(0.52, 0.39, 0.92) * plum;
    vec3 tissue = vec3(0.005, 0.002, 0.012) + structure * highlights * smoothstep(4.0, 19.0, scale);
    if (inspected > 0.0) {
        float supplied = smoothstep(0.72, 0.92, field.r);
        tissue += supplied * (vec3(0.085, 0.038, 0.16) + vec3(0.12, 0.055, 0.19) * structure);
    }
    gl_FragColor = vec4(tissue * field.a, field.a + shade * (1.0 - field.a));
}
