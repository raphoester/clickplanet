attribute vec3 along;
uniform float pixelsPerRadian;
uniform float pixelRatio;
uniform float spacing;
uniform float arcLength;
uniform float motion;
uniform float time;
uniform bool remote;
varying vec4 vLine;

void main() {
    vec2 axis = (normalMatrix * along).xy;
    vec2 across = vec2(-axis.y, axis.x) / max(length(axis), 0.0001);
    float px = pixelRatio / max(1.0, pixelsPerRadian);
    float width = clamp(spacing * 0.21, 4.0 * px, 11.0 * px);
    float arch = sin(uv.x * 3.141593);
    float clock = time * motion;
    float lengthPx = arcLength / px;
    float phase = uv.x * clamp(lengthPx / 15.0, 5.0, 98.0);
    float twist = sin(phase - 1.9 * clock) + 0.39 * sin(phase * 2.1 + 1.3 * clock);
    vec4 view = modelViewMatrix * vec4(position, 1.0);
    float sweep = remote ? arch * (1.7 * twist + 0.8 * sin(uv.x * 7.0)) : 0.0;
    view.xy += across * width * (uv.y * (remote ? 2.0 : 1.0) + sweep);
    gl_Position = projectionMatrix * view;
    vLine = vec4(uv, (normalMatrix * position).z, clamp(lengthPx / 88.0, 1.0, 96.0));
}
