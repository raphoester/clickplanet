import {EMAIL_KEY, EmailKeyBackend, KeyOutcome} from "../../backends/emails.ts"

type Step = "ask" | "stopped" | "unknown"

// The page a marketing mail's Unsubscribe link opens, /emails?k=<key>. One button, and never a stop on load: mail
// scanners open the links before people do. A key that is not one reads a plain line at once, a key the server does
// not know once pressed.
export function emailsPage(root: ParentNode, key: string | null, backend: EmailKeyBackend) {
    const steps = [...root.querySelectorAll<HTMLElement>("[data-step]")]
    const buttons = [...root.querySelectorAll<HTMLButtonElement>("[data-stop], [data-resume]")]
    const failure = root.querySelector<HTMLElement>("[data-failure]")
    const backOn = root.querySelector<HTMLElement>("[data-back-on]")

    const show = (step: Step) => {
        for (const element of steps) element.hidden = element.dataset.step !== step
    }

    if (key === null || !EMAIL_KEY.test(key)) {
        show("unknown")
        return
    }
    show("ask")

    const press = (selector: string, call: (key: string) => Promise<KeyOutcome>, after: () => void) => {
        root.querySelector<HTMLButtonElement>(selector)?.addEventListener("click", async () => {
            for (const button of buttons) button.disabled = true
            if (failure) failure.hidden = true
            try {
                if (await call(key) === "unknown") show("unknown")
                else after()
            } catch (e) {
                console.error("The marketing emails were not changed", e)
                if (failure) failure.hidden = false
            } finally {
                for (const button of buttons) button.disabled = false
            }
        })
    }

    press("[data-stop]", (k) => backend.stop(k), () => show("stopped"))
    press("[data-resume]", (k) => backend.resume(k), () => {
        show("ask")
        if (backOn) backOn.hidden = false
    })
}
