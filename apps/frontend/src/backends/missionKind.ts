import {MissionKind} from "../gen/grpc/missions/v1/kind_pb.ts"
import {MissionOrder} from "./missions.ts"

// The kind of a mission's rate, in progression's and coins' answers alike.
export function orderKindOf(kind: MissionKind): MissionOrder["kind"] | undefined {
    switch (kind) {
        case MissionKind.TAKE_FOR:
            return "takeFor"
        case MissionKind.TAKE_FROM:
            return "takeFrom"
        case MissionKind.TAKE_IN:
            return "takeIn"
        case MissionKind.TAKE_FROM_IN:
            return "takeFromIn"
        case MissionKind.CATCH_BOXES:
            return "catchBoxes"
        case MissionKind.ANSWER_QUIZZES:
            return "answerQuizzes"
        case MissionKind.BOMB_IN:
            return "bombIn"
        case MissionKind.SHIELD_TILES:
            return "shieldTiles"
        case MissionKind.FORTIFY_TILES:
            return "fortifyTiles"
        case MissionKind.UNSPECIFIED:
            return undefined
    }
}
