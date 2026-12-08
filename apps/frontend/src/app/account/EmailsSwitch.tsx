import {useEffect, useState} from "react"
import {MarketingEmailsBackend} from "../../backends/emails.ts"
import Switch from "@clickplanet/ui/Switch.tsx"
import {t} from "../../i18n/page.ts"

// A signed-in account's marketing emails, beside the clips' switch: the promo module keeps the no, not the account.
export default function EmailsSwitch({emails}: {emails: MarketingEmailsBackend}) {
    const [on, setOn] = useState<boolean>()
    const [saving, setSaving] = useState(false)
    const [failed, setFailed] = useState(false)

    useEffect(() => {
        let live = true
        emails.emailsOn().then(
            (read) => {
                if (live) setOn(read)
            },
            (e) => console.error("Could not read whether the marketing emails are on", e),
        )
        return () => {
            live = false
        }
    }, [emails])

    if (on === undefined) return null

    const save = async (wanted: boolean) => {
        setOn(wanted)
        setSaving(true)
        setFailed(false)
        try {
            setOn(await emails.setEmailsOn(wanted))
        } catch {
            setOn(!wanted)
            setFailed(true)
        } finally {
            setSaving(false)
        }
    }

    return <div className="account-clips" aria-busy={saving}>
        <div className="panel-box">
            <Switch label={t("account.marketingEmails")} checked={on} disabled={saving} onChange={(wanted) => void save(wanted)}/>
        </div>
        {failed && <p className="account-failure" role="alert">{t("account.marketingEmailsFailed")}</p>}
    </div>
}
