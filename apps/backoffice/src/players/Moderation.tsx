import {endOf, permanent, PERMANENT} from "./permanent.ts"
import {useState} from "react"
import {AntibotAdmin, ChatAdmin} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {WrongDecision} from "../decisions/WrongDecision.tsx"
import {timeOf} from "../components/time.ts"
import {MuteKind} from "../gen/grpc/chat/v1/chat_pb.ts"
import {
    ban, bannedWords, DEFAULT_MUTE_SECONDS, LADDER, MAX_REASON_LENGTH, mute, MUTE_KINDS, muteWordsOf, refusalOf, unban,
    Mutings, Unbanned, unmute, warn, warnedWords,
} from "./actions.ts"
import {Caller, isAccount} from "./caller.ts"
import {BAN_CHOICES, Choice, termOf, MUTE_CHOICES} from "./durations.ts"

type MuteProps = {chat: ChatAdmin, accountId: string, who: string, onDone?: () => void}

export function MuteAction({chat, accountId, who, onDone}: MuteProps) {
    const [kind, setKind] = useState(MuteKind.CHAT)
    const [muteFor, setMuteFor] = useState(DEFAULT_MUTE_SECONDS)
    const [reason, setReason] = useState("")
    const words = muteWordsOf(kind)

    return (
        <div className="act">
            <MuteKindPicker value={kind} onChange={setKind}/>
            <DurationPicker label="Mute for" choices={MUTE_CHOICES} value={muteFor} onChange={setMuteFor}/>
            <ReasonField value={reason} onChange={setReason}/>
            <ConfirmAction
                label="Mute"
                question={`Mute ${words.of(who)} in the chat ${termOf(MUTE_CHOICES, muteFor)}?`}
                run={() => mute(chat, accountId, muteFor, kind, reason)}
                said={muted => `${words.muted} ${endOf(muted.until)}.`}
                refusal={err => refusalOf("mute", err)}
                onDone={onDone}
            />
        </div>
    )
}

// Lifts the mutes of one kind: a mute of the other kind stays.
export function UnmuteAction({chat, accountId, who, onDone, mutings}: MuteProps & {mutings?: Mutings}) {
    const [kind, setKind] = useState(MuteKind.CHAT)
    const [reason, setReason] = useState("")
    const words = muteWordsOf(kind)
    const active = kind === MuteKind.CHAT ? mutings?.chat : mutings?.gifs

    return (
        <div className="act">
            <MuteKindPicker value={kind} onChange={setKind}/>
            {active?.decisionId ? <WrongDecision id={active.decisionId}/> : <>
                <ReasonField value={reason} onChange={setReason}/>
                <ConfirmAction
                    label="Unmute"
                    question={`Unmute ${words.of(who)} in the chat now?`}
                    run={() => unmute(chat, accountId, kind, reason)}
                    said={unmuted => `${words.unmuted}. The mute was ${permanent(unmuted.until) ? "permanent" : endOf(unmuted.until)}.`}
                    refusal={err => refusalOf("unmute", err)}
                    onDone={onDone}
                />
            </>}
        </div>
    )
}

// Kept with the action in the account's moderation history.
export function ReasonField({value, onChange}: {value: string, onChange: (reason: string) => void}) {
    return (
        <label className="picker">
            <span className="muted">Reason (optional)</span>
            <input type="text" maxLength={MAX_REASON_LENGTH} value={value} onChange={event => onChange(event.target.value)}/>
        </label>
    )
}

export function MuteKindPicker({value, onChange}: {value: MuteKind, onChange: (kind: MuteKind) => void}) {
    return (
        <label className="picker">
            <span className="muted">Mute what</span>
            <select value={value} onChange={event => onChange(Number(event.target.value) as MuteKind)}>
                {MUTE_KINDS.map(each => <option key={each.kind} value={each.kind}>{each.label}</option>)}
            </select>
        </label>
    )
}

type BanProps = {antibot: AntibotAdmin, caller: Caller, who: string, onDone?: () => void}

export function BanAction({antibot, caller, who, onDone}: BanProps) {
    const [banFor, setBanFor] = useState(LADDER)
    const choices = isAccount(caller) ? BAN_CHOICES : BAN_CHOICES.filter(choice => choice.seconds !== PERMANENT)
    const [reason, setReason] = useState("")

    return (
        <div className="act">
            <DurationPicker label="Ban for" choices={choices} value={banFor} onChange={setBanFor}/>
            <ReasonField value={reason} onChange={setReason}/>
            <ConfirmAction
                label="Ban"
                tone="danger"
                question={`Ban ${who} ${termOf(BAN_CHOICES, banFor)}?`}
                run={() => ban(antibot, caller, banFor, reason)}
                said={bannedWords}
                refusal={err => refusalOf("ban", err)}
                onDone={onDone}
            />
        </div>
    )
}

export function UnbanAction({antibot, caller, who, onDone}: BanProps) {
    const [reason, setReason] = useState("")

    return (
        <div className="act">
            <p className="hint">For a ban that was a mistake. It forgets the latest offence, ended or running.</p>
            <ReasonField value={reason} onChange={setReason}/>
            <ConfirmAction
                label="Unban"
                question={`Lift the latest ban of ${who} and forget its offence?`}
                run={() => unban(antibot, caller, reason)}
                said={unbannedWords}
                refusal={err => refusalOf("unban", err)}
                onDone={onDone}
            />
        </div>
    )
}

type WarnProps = {antibot: AntibotAdmin, accountId: string, who: string, onDone?: () => void}

// A warning is an account's: the antibot warns no address.
export function WarnAction({antibot, accountId, who, onDone}: WarnProps) {
    return (
        <div className="act">
            <ConfirmAction
                label="Warn"
                question={`Show ${who} the "One account per player" warning?`}
                run={() => warn(antibot, accountId)}
                said={warnedWords}
                refusal={err => refusalOf("warn", err)}
                onDone={onDone}
            />
        </div>
    )
}

function unbannedWords(lifted: Unbanned): string {
    const until = lifted.until === undefined ? "" : `: its ban was ${permanent(lifted.until) ? "permanent" : endOf(lifted.until)}`
    const pardoned = lifted.pardonedUntil === undefined ? "" : ` Pardoned until ${timeOf(lifted.pardonedUntil)}.`
    return `Lifted offence ${lifted.offence}${until}.${pardoned}`
}

type PickerProps = {label: string, choices: Choice[], value: number, onChange: (seconds: number) => void}

function DurationPicker({label, choices, value, onChange}: PickerProps) {
    return (
        <label className="picker">
            <span className="muted">{label}</span>
            <select value={value} onChange={event => onChange(Number(event.target.value))}>
                {choices.map(choice => <option key={choice.seconds} value={choice.seconds}>{choice.label}</option>)}
            </select>
        </label>
    )
}
