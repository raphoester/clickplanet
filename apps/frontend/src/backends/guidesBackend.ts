import {createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {GuideService} from "../gen/grpc/guides/v1/guides_connect.ts"
import {Guide as GuidePb, Mark as MarkPb} from "../gen/grpc/guides/v1/guides_pb.ts"
import {Guide, GuidesBackend, Mark, MARKS_PER_CALL} from "./guides.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {Config, retrying} from "@clickplanet/net/transport.ts"

export function newGuideServiceClient(config: Config): PromiseClient<typeof GuideService> {
    return createPromiseClient(GuideService, createConnectTransport({
        baseUrl: config.baseUrl,
        interceptors: config.interceptors,
        useBinaryFormat: true,
        useHttpGet: true,
        defaultTimeoutMs: config.timeoutMs ?? 5000,
    }))
}

const WIRE: Readonly<Record<Guide, GuidePb>> = {
    leaderboard: GuidePb.LEADERBOARD,
    fortify: GuidePb.FORTIFY,
    bonusWon: GuidePb.BONUS_WON,
    bonusUsed: GuidePb.BONUS_USED,
    recruiterWelcome: GuidePb.RECRUITER_WELCOME,
    mission: GuidePb.MISSION,
    battle: GuidePb.BATTLE,
    battleTeaser: GuidePb.BATTLE_TEASER,
    round: GuidePb.ROUND,
    streak: GuidePb.STREAK,
    streakFreeze: GuidePb.STREAK_FREEZE,
    worldGrew: GuidePb.WORLD_GREW,
    clip: GuidePb.CLIP,
    flagPlayed: GuidePb.FLAG_PLAYED,
    videoLoss: GuidePb.VIDEO_LOSS,
    flagSubmission: GuidePb.FLAG_SUBMISSION,
    flagRow: GuidePb.FLAG_ROW,
}

const GUIDE_OF = new Map(Object.entries(WIRE).map(([guide, wire]) => [wire, guide as Guide]))

// A guide this build does not name is left out: a newer server's.
export function markOf(mark: MarkPb): Mark | undefined {
    const guide = GUIDE_OF.get(mark.guide)
    return guide === undefined ? undefined : {guide, key: mark.key, at: Number(mark.atUnixMs)}
}

export class ConnectGuidesBackend implements GuidesBackend {
    constructor(
        private readonly client: PromiseClient<typeof GuideService>,
        private readonly session: SessionProvider,
    ) {
    }

    public async marks(): Promise<Mark[] | undefined> {
        const token = await this.session.identity()
        if (!token) return undefined

        const headers = new Headers({[SESSION_HEADER]: token})
        const res = await retrying(() => this.client.getGuides({}, {headers}), "GetGuides")
        return res.marks.flatMap((mark) => markOf(mark) ?? [])
    }

    // A mark sent twice changes nothing: the server keeps the later time.
    public async mark(marks: readonly Mark[]): Promise<boolean> {
        const token = await this.session.identity()
        if (!token) return false

        const headers = new Headers({[SESSION_HEADER]: token})
        for (let from = 0; from < marks.length; from += MARKS_PER_CALL) {
            const sent = marks.slice(from, from + MARKS_PER_CALL).map(({guide, key, at}) =>
                new MarkPb({guide: WIRE[guide], key, atUnixMs: BigInt(Math.round(at))}))
            await retrying(() => this.client.markGuides({marks: sent}, {headers}), "MarkGuides")
        }
        return true
    }

    public listenForAccount(onAccount: () => void): () => void {
        return this.session.listenForTokens?.(() => onAccount()) ?? (() => {})
    }
}
