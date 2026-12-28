uniform vec3 source;
uniform vec3 tangentDir;
uniform float angle;
uniform float travel;
uniform float convoy;
uniform float pixelsPerRadian;
uniform float pixelRatio;

varying vec4 vTrail;
varying float vFacing;

void main() {
    float t = position.x;
    float lane = position.z;
    float px = pixelRatio / max(1.0, pixelsPerRadian);
    if (lane > 2.5) {
        vec3 end = source * cos(angle) + tangentDir * sin(angle);
        vFacing = (normalMatrix * end).z;
        vec4 landing = modelViewMatrix * vec4(end, 1.0);
        landing.xy += position.xy * ((convoy > 0.0 ? 15.0 : 10.0) * px);
        gl_Position = projectionMatrix * landing;
        vTrail = vec4(position.xy, lane, 1.0);
        return;
    }
    float s = angle * t;
    vec3 n = source * cos(s) + tangentDir * sin(s);
    vec3 along = tangentDir * cos(s) - source * sin(s);
    float arch = sin(3.14159265 * t);
    float lift = 1.0 + 0.075 * arch;
    vec3 normal = normalMatrix * n;
    vFacing = normal.z;
    vec2 axis = (normalMatrix * (along * lift + n * (0.075 * 3.14159265 / angle * cos(3.14159265 * t)))).xy;
    vec2 across = vec2(-axis.y, axis.x) / max(length(axis), 0.001);
    float lag = (travel - t) * angle / px;
    float twist = sin(s * 14.0 + lane * 3.6 - travel * 11.0);
    float separation = arch * smoothstep(0.0, 40.0, lag) * (lane * 3.2 + twist * (0.7 + abs(lane) * 1.4));
    if (convoy > 0.0) separation += arch * smoothstep(0.0, 10.0, lag) * lane * 4.0;
    float edge = position.y * (lane == 0.0 ? 16.0 : (convoy > 0.0 ? 6.0 : 2.5));
    vec4 view = modelViewMatrix * vec4(n * lift, 1.0);
    view.xy += across * px * (edge + separation);
    gl_Position = projectionMatrix * view;
    vTrail = vec4(lag, edge, lane, t);
}
