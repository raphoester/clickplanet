import {useEffect} from "react"
import {ShownNamesBackend} from "../../backends/clips.ts"
import {LandingStore} from "../../domain/landing.ts"
import {marked} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useNews} from "./newsStore.ts"

const WELCOMED = "welcomed"

// A newcomer who came by a player's address is told who called it, once per account, when the map is up and the
// account's marks are known: the recruiter's name only as the clips let a video show it.
export function useWelcomeLine(names: ShownNamesBackend, landings: LandingStore, ready: boolean, flagName: string) {
    const tellWelcome = useNews((news) => news.tellWelcome)
    const known = useGuides((guides) => guides.known)

    useEffect(() => {
        if (!ready || !known || marked(useGuides.getState().marks, "recruiterWelcome", WELCOMED)) return
        const recruiter = landings.read()?.recruiterAccountId
        if (recruiter === undefined) return
        let live = true
        names.shownNames([recruiter]).then(
            (shown) => {
                if (!live) return
                useGuides.getState().mark("recruiterWelcome", WELCOMED)
                const name = shown.get(recruiter)
                if (name !== undefined) tellWelcome(name, flagName)
            },
            (e) => console.error("could not read the name of who called you", e),
        )
        return () => {
            live = false
        }
    }, [names, landings, ready, known, flagName, tellWelcome])
}
