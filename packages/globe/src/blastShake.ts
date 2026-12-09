import * as THREE from "three"

// Another player's bomb is heard this loud, your own at 1.
export const DISTANT_BOMB_VOLUME = 0.45

const SHAKE_SECONDS = 0.5

export type BlastShake = {
    // The dropper's screen shakes from the impact, at seconds.
    startAt(seconds: number): void
    // Moves the camera for one frame; true while it shakes. With no motion (the blast uniforms' `motion`) it never does.
    apply(seconds: number, camera: THREE.OrthographicCamera, motion: number): boolean
    // After the render, or OrbitControls reads the shake back as the player turning.
    undo(camera: THREE.Camera): void
}

export function createBlastShake(): BlastShake {
    const shake = new THREE.Vector3()
    let from: number | undefined

    return {
        startAt(seconds) {
            from = seconds
        },
        apply(seconds, camera, motion) {
            if (from === undefined || motion <= 0) return false
            const s = seconds - from
            if (s > SHAKE_SECONDS) {
                from = undefined
                return false
            }
            if (s < 0) return false
            const amplitude = 0.015 * (1 - s / SHAKE_SECONDS) ** 2 / camera.zoom
            shake.set(Math.random() - 0.5, Math.random() - 0.5, Math.random() - 0.5).multiplyScalar(amplitude)
            camera.position.add(shake)
            return true
        },
        undo(camera) {
            camera.position.sub(shake)
            shake.set(0, 0, 0)
        },
    }
}
