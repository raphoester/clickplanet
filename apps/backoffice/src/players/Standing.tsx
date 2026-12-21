import {WrongDecision} from "../decisions/WrongDecision.tsx"
import {endOf} from "./permanent.ts"
import {timeOf} from "../components/time.ts"
import {Call} from "../useCall.ts"
import {MuteKind} from "../gen/grpc/chat/v1/chat_pb.ts"
import {confirmedWords, Muting, Mutings, muteWordsOf, Reading} from "./actions.ts"

type Props = {reading: Call<Reading>, muting?: Call<Mutings>, shown?: (string | undefined)[]}

// Where a player stands, at a glance: banned or not, its offences, the jury's opinion, its warning, its notice for
// sharing a connection, and muted or not for an account, from the whole chat or from its GIFs.
export function Standing({reading, muting, shown}: Props) {
    return (
        <div className="standing">
            <Antibot reading={reading}/>
            {muting !== undefined && <Mute muting={muting} shown={shown}/>}
        </div>
    )
}

function Antibot({reading}: {reading: Call<Reading>}) {
    if (reading.state === "loading") return <span className="muted">Reading the antibot…</span>
    if (reading.state === "failed") return <span className="muted">The antibot could not be read.</span>
    if (!reading.value.on) return <span className="muted">Antibot off</span>
    const value = reading.value.value
    return (
        <>
            {value.banned === true
                ? (
                    <span className="status status-bad">
                        Banned {endOf(value.bannedUntil?.toDate() ?? new Date())}, offence {value.offence}
                    </span>
                )
                : <span className="status status-good">Not banned</span>}
            {value.guilty === true && <span className="status status-bad">Jury: guilty</span>}
            {value.guilty !== true && value.suspects > 0 && (
                <span className="status status-warn">{value.suspects} of {value.minSuspects} suspects</span>
            )}
            {value.pardonedUntil !== undefined && (
                <span className="status">Pardoned until {timeOf(value.pardonedUntil.toDate())}</span>
            )}
            {value.warnedAt !== undefined && (
                <span className="status status-warn">
                    Warned {timeOf(value.warnedAt.toDate())}, {confirmedWords(value.warningAcknowledgedAt?.toDate())}
                </span>
            )}
            {value.noticedAt !== undefined && (
                <span className="status">
                    Shared a connection {timeOf(value.noticedAt.toDate())}, {confirmedWords(value.noticeAcknowledgedAt?.toDate())}
                </span>
            )}
        </>
    )
}

function Mute({muting, shown}: {muting: Call<Mutings>, shown?: Props["shown"]}) {
    if (muting.state === "loading") return <span className="muted">Reading the chat…</span>
    if (muting.state === "failed") return <span className="muted">The mute could not be read.</span>
    const {chat, gifs} = muting.value
    return (
        <>
            {chat === undefined
                ? <span className="status status-good">Not muted</span>
                : <Muted kind={MuteKind.CHAT} muting={chat} shown={shown}/>}
            {gifs !== undefined && <Muted kind={MuteKind.GIFS} muting={gifs} shown={shown}/>}
        </>
    )
}

function Muted({kind, muting, shown}: {kind: MuteKind, muting: NonNullable<Muting>, shown?: Props["shown"]}) {
    return (
        <>
            <span className="status status-bad">
                {muteWordsOf(kind).muted} {endOf(muting.until)}{muting.byNetwork && ", by a mute on its network"}
            </span>
            {!shown?.includes(muting.decisionId) && <WrongDecision id={muting.decisionId}/>}
        </>
    )
}
