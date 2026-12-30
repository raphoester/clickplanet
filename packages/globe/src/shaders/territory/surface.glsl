varying vec3 vWorld;
uniform sampler2D surface;

void main() {
    // The same ray onto the unit sphere as the territory layer.
    vec3 forward = -vec3(viewMatrix[0][2], viewMatrix[1][2], viewMatrix[2][2]);
    float along = dot(vWorld, forward);
    float inside = along * along - dot(vWorld, vWorld) + 1.0;
    if (inside < 0.0) discard;
    vec3 ground = normalize(vWorld + forward * (-along - sqrt(max(inside, 0.0))));
    vec2 at = vec2(0.5 + atan(ground.z, -ground.x) / 6.28318530718,
                   0.5 + asin(clamp(ground.y, -1.0, 1.0)) / 3.14159265359);
    vec4 colour = texture2D(surface, at);
    // The sea was cleared to transparent black. Undo filtering against it at the coastline.
    if (colour.a < 0.5) discard;
    gl_FragColor = vec4(colour.rgb / colour.a, 1.0);
}
