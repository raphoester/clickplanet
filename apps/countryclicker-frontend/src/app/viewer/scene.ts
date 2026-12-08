import * as THREE from 'three';
import {createAtmosphere, SKY} from "./atmosphere.ts";
import {layoutViewport} from "./viewport.ts";
import {createEarth} from "./earth.ts";

export const MAX_PIXEL_RATIO = 2;

export function setupScene(container: HTMLElement) {
    const scene = new THREE.Scene();
    const cameraSize = 1;
    const {width, height} = layoutViewport();
    const aspect = width / height;
    const camera = new THREE.OrthographicCamera(
        -cameraSize * aspect, cameraSize * aspect,
        cameraSize, -cameraSize, 0.01, 100
    );

    camera.position.z = 5

    const renderer = new THREE.WebGLRenderer({antialias: true});
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, MAX_PIXEL_RATIO));
    renderer.setSize(width, height);
    renderer.setClearColor(SKY);
    container.appendChild(renderer.domElement);

    const cleanup = () => {
        renderer.setAnimationLoop(null);
        disposeScene(scene);
        renderer.domElement.remove();
        renderer.dispose();
        renderer.forceContextLoss();
    }

    return {scene, camera, cameraSize, renderer, cleanup};
}

export function disposeScene(scene: THREE.Scene) {
    scene.traverse((object) => {
        const {geometry, material} = object as Partial<THREE.Mesh>;
        geometry?.dispose();
        for (const single of Array.isArray(material) ? material : material ? [material] : []) {
            disposeMaterial(single);
        }
    });
    scene.clear();
}

export function disposeMaterial(material: THREE.Material) {
    for (const value of Object.values(material)) {
        if (value instanceof THREE.Texture) value.dispose();
    }
    if (material instanceof THREE.ShaderMaterial) {
        for (const uniform of Object.values(material.uniforms)) {
            if (uniform.value instanceof THREE.Texture) uniform.value.dispose();
        }
    }
    material.dispose();
}

// The open sea and the light over it; the ground is the territory layer's.
export function addEarth(scene: THREE.Scene, sphere: THREE.BufferGeometry): void {
    scene.add(createEarth(true, sphere));
    scene.add(createAtmosphere());
}
