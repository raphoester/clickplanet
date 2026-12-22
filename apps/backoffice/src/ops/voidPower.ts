import type {PartialMessage} from "@bufbuild/protobuf"
import type {VoidControls} from "../gen/grpc/planet/v1/admin_pb.ts"

// The back office and the game server roll out independently. During a
// rolling update an older server still speaks the original 50–200 scale.
export function powerLimits(c?: VoidControls) {
    const max = c?.maxStrength || 200
    const min = c?.maxStrength ? 10 : 50
    const step = (by: number) => by ? Math.min(max, Math.max(min, (c?.strength ?? 100) + by)) : 100
    return {min, max, step}
}

export function powerSettings(c: VoidControls | undefined, patch: PartialMessage<VoidControls>) {
    return {
        strength: c?.strength ?? 100, automatic: c?.automatic ?? true, contain: c?.contain ?? false,
        ...(c?.maxStrength && {maxStrength: c.maxStrength}), ...patch,
    }
}
