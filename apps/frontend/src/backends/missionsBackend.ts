import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {FlagMissionService} from "../gen/grpc/flagmissions/v1/flagmissions_connect.ts"
import {FlagMission as FlagMissionPb, FlagMissionEvent} from "../gen/grpc/flagmissions/v1/flagmissions_pb.ts"
import {MissionService} from "../gen/grpc/missions/v1/missions_connect.ts"
import {
    GetMissionsResponse,
    Mission as MissionPb,
    MissionEvent,
    MissionReward as MissionRewardPb,
} from "../gen/grpc/missions/v1/missions_pb.ts"
import {
    MissionSlate,
    FlagMission,
    FlagMissionOrder,
    Mission,
    MissionOrder,
    MissionsBackend,
} from "./missions.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {Config, NO_TIMEOUT, openStream, retrying} from "@clickplanet/net/transport.ts"

export function newMissionServiceClient(config: Config): PromiseClient<typeof MissionService> {
    return createPromiseClient(MissionService, createConnectTransport({
        baseUrl: config.baseUrl,
        interceptors: config.interceptors,
        useBinaryFormat: true,
        defaultTimeoutMs: config.timeoutMs ?? 5000,
    }))
}

export function newFlagMissionServiceClient(config: Config): PromiseClient<typeof FlagMissionService> {
    return createPromiseClient(FlagMissionService, createConnectTransport({
        baseUrl: config.baseUrl,
        interceptors: config.interceptors,
        useBinaryFormat: true,
        defaultTimeoutMs: config.timeoutMs ?? 5000,
    }))
}

// The player's own missions and its flag's mission are two services, read and followed side by side.
export class ConnectMissionsBackend implements MissionsBackend {
    constructor(
        private readonly client: PromiseClient<typeof MissionService>,
        private readonly flags: PromiseClient<typeof FlagMissionService>,
        private readonly session: SessionProvider,
    ) {
    }

    public async missions(): Promise<MissionSlate> {
        const [day, flag] = await Promise.all([
            this.authenticated((headers) => retrying(() => this.client.getMissions({}, {headers}), "GetMissions")),
            this.authenticated((headers) => retrying(() => this.flags.getFlagMission({}, {headers}), "GetFlagMission")),
        ])
        return {...slateOf(day), flagMission: flag.flagMission && flagMissionOf(flag.flagMission)}
    }

    public follow(onDay: (day: MissionSlate) => void): () => void {
        let mine: MissionSlate | undefined
        let flagMission: FlagMission | undefined
        const tell = () => {
            if (mine) onDay({...mine, flagMission})
        }
        const stopMine = this.listen(
            (signal, headers) => this.client.listenForEvents({}, {signal, timeoutMs: NO_TIMEOUT, headers}),
            (event: MissionEvent) => {
                if (event.event.case !== "missions") return
                mine = slateOf(event.event.value)
                tell()
            },
            "missions",
        )
        const stopFlag = this.listen(
            (signal, headers) => this.flags.listenForEvents({}, {signal, timeoutMs: NO_TIMEOUT, headers}),
            (event: FlagMissionEvent) => {
                if (event.event.case !== "flagMission") return
                const read = event.event.value.flagMission
                flagMission = read && flagMissionOf(read)
                tell()
            },
            "flag missions",
        )
        return () => {
            stopMine()
            stopFlag()
        }
    }

    private listen<T>(
        open: (signal: AbortSignal, headers: Record<string, string>) => AsyncIterable<T>,
        onMessage: (message: T) => void,
        what: string,
    ): () => void {
        const session = this.session
        let stop = () => {}
        stop = openStream(
            async function* (signal) {
                const token = await session.token()
                if (!token) return
                try {
                    yield* open(signal, {[SESSION_HEADER]: token})
                } catch (e) {
                    if (e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.NotFound)) {
                        stop()
                        return
                    }
                    if (e instanceof ConnectError && e.code === Code.Unauthenticated) session.invalidate()
                    throw e
                }
            },
            onMessage,
            what,
        )
        return () => stop()
    }

    private async authenticated<T>(call: (headers: Headers) => Promise<T>): Promise<T> {
        try {
            return await call(await this.headers())
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw e

            this.session.invalidate()
            return await call(await this.headers())
        }
    }

    private async headers(): Promise<Headers> {
        const token = await this.session.token()

        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)
        return headers
    }
}

function slateOf(res: GetMissionsResponse): MissionSlate {
    return {
        missions: res.missions.flatMap((mission) => missionOf(mission) ?? []),
        paused: res.paused,
        ...(res.nextAtUnixMs === undefined ? {} : {nextAt: Number(res.nextAtUnixMs)}),
    }
}

function missionOf(mission: MissionPb): Mission | undefined {
    const order = orderOf(mission.kind)
    if (!order || !paysXp(mission.reward)) return undefined
    return {id: mission.id, order, done: mission.done, paid: mission.paid}
}

function orderOf(kind: MissionPb["kind"]): MissionOrder | undefined {
    switch (kind.case) {
        case "takeFor":
        case "takeFrom":
        case "takeIn":
            return {kind: kind.case, country: kind.value.countryId, goal: kind.value.goal, taken: kind.value.taken}
        case "takeFromIn":
            return {
                kind: kind.case, country: kind.value.countryId, ground: kind.value.groundId,
                goal: kind.value.goal, taken: kind.value.taken,
            }
        case "bombIn":
            return {kind: kind.case, country: kind.value.countryId, goal: kind.value.goal, reached: kind.value.dropped}
        case "shieldTiles":
            return {kind: kind.case, shields: kind.value.shields, goal: kind.value.goal, reached: kind.value.shielded}
        case "catchBoxes":
            return {kind: kind.case, goal: kind.value.goal, reached: kind.value.caught}
        case "answerQuizzes":
            return {kind: kind.case, goal: kind.value.goal, reached: kind.value.answered}
        case "fortifyTiles":
            return {kind: kind.case, goal: kind.value.goal, reached: kind.value.fortified}
        case undefined:
            return undefined
    }
}

function flagMissionOf(mission: FlagMissionPb): FlagMission | undefined {
    const order = flagOrderOf(mission.kind)
    return order && {id: mission.id, order, points: mission.points, done: mission.done}
}

function flagOrderOf(kind: FlagMissionPb["kind"]): FlagMissionOrder | undefined {
    switch (kind.case) {
        case "takeIn":
            return {kind: kind.case, country: kind.value.countryId, goal: kind.value.goal, taken: kind.value.taken}
        case "breakShields":
            return {kind: kind.case, country: kind.value.countryId, goal: kind.value.goal, reached: kind.value.broken}
        case undefined:
            return undefined
    }
}

function paysXp(reward: MissionRewardPb | undefined): boolean {
    switch (reward?.kind.case) {
        case "xp":
            return true
        case undefined:
            return false
    }
}
