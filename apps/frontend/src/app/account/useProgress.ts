import {useEffect, useState} from "react"
import {Me} from "../../backends/account.ts"
import {TakesByCountry, TitleDashboard} from "../../backends/progression.ts"
import {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {useReadsAfterClicks} from "../clicks/useAcceptedClicks.ts"
import {AccountStore} from "./accountStore.ts"

// A signed-in player's titles and takes by country, read when the account loads and again once its clicks settle. The
// phone's Progress tab and the desktop's profile both show them.
export type Titles =
    | {kind: "loading"}
    | {kind: "failed"}
    | {kind: "ready", dashboard: TitleDashboard}

export function useTitles(store: AccountStore, me: Me, listenForClicks: ListenForClicks | undefined): [Titles, () => void] {
    const [titles, setTitles] = useState<Titles>({kind: "loading"})
    const [read, setRead] = useState(0)
    const reads = useReadsAfterClicks(listenForClicks)

    useEffect(() => {
        let stale = false
        store.titles().then(
            (dashboard) => {
                if (!stale) setTitles({kind: "ready", dashboard})
            },
            (e) => {
                console.error("Could not read the titles", e)
                if (!stale) setTitles((current) => current.kind === "ready" ? current : {kind: "failed"})
            },
        )
        return () => {
            stale = true
        }
    }, [store, me, read, reads])

    return [titles, () => setRead((n) => n + 1)]
}

export function useTakesByCountry(store: AccountStore, me: Me, listenForClicks: ListenForClicks | undefined): TakesByCountry | undefined {
    const [taken, setTaken] = useState<TakesByCountry>()
    const reads = useReadsAfterClicks(listenForClicks)

    useEffect(() => {
        let stale = false
        store.takesByCountry().then(
            (read) => {
                if (!stale) setTaken(read)
            },
            (e) => console.error("Could not read the countries played for and against", e),
        )
        return () => {
            stale = true
        }
    }, [store, me, reads])

    return taken
}
