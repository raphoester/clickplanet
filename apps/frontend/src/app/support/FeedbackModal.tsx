import {useState} from "react"
import {FeedbackBackend, PageContext} from "../../backends/support.ts"
import Choices from "@clickplanet/ui/Choices.tsx"
import NoteModal from "./NoteModal.tsx"
import {Key} from "../../i18n/translator.ts"
import {t} from "../../i18n/page.ts"

export type FeedbackModalProps = {
    support: FeedbackBackend
    pageContext: () => PageContext
    hasEmail: boolean
    onClose: () => void
}

type Kind = "idea" | "bug"

type Writing = {label: Key, placeholder?: Key}

const KINDS: {value: Kind, label: Key}[] = [
    {value: "idea", label: "feedback.idea"},
    {value: "bug", label: "feedback.bug"},
]

const WRITING: Record<Kind, Writing> = {
    idea: {label: "feedback.ideaLabel", placeholder: "feedback.ideaPlaceholder"},
    bug: {label: "feedback.bugLabel", placeholder: "feedback.bugPlaceholder"},
}

const UNPICKED: Writing = {label: "feedback.messageLabel"}

export default function FeedbackModal({support, pageContext, hasEmail, onClose}: FeedbackModalProps) {
    const [kind, setKind] = useState<Kind>()
    const writing = kind ? WRITING[kind] : UNPICKED

    const send = async (text: string, attachmentIds: string[], replyAddress?: string) => {
        switch (kind) {
            case "idea":
                return support.suggestFeature(text, pageContext(), attachmentIds, replyAddress)
            case "bug":
                return support.reportBug(text, pageContext(), attachmentIds, replyAddress)
            case undefined:
                return
        }
    }

    return <NoteModal title={t("feedback.title")}
                      label={t(writing.label)}
                      placeholder={writing.placeholder === undefined ? "" : t(writing.placeholder)}
                      asked={<Choices label={t("feedback.kind")} options={KINDS.map(({value, label}) => ({value, label: t(label)}))} picked={kind} onPick={setKind}/>}
                      ready={kind !== undefined}
                      files={support}
                      asksAddress={!hasEmail}
                      onSend={send}
                      onClose={onClose}/>
}
