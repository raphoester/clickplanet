varying vec3 vViewNormal;
varying vec3 vGround;

void main() {
    vViewNormal = normalize(normalMatrix * normal);
    vGround = (modelMatrix * vec4(position, 1.0)).xyz;
    gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
}
