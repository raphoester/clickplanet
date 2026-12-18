import {ReactElement, useMemo} from "react"
import {GraffitiView} from "../graffiti/GraffitiView.tsx"
import {EvaluationsView} from "../evaluations/EvaluationsView.tsx"
import {ModerationPage, Opened, Route} from "../navigation.ts"
import {callerOf, idOf} from "../players/caller.ts"
import {PlayersPage} from "../players/PlayersPage.tsx"
import {ReportsView} from "../reports/ReportsView.tsx"
import {SubmissionsView} from "../submissions/SubmissionsView.tsx"
import {NotesView} from "../support/NotesView.tsx"

type Props = {
    page: ModerationPage
    item: string
    setRoute: (route: Route) => void
    known?: Opened
    openPlayer: (opened: Opened) => void
}

export default function Moderation({page, item, setRoute, known, openPlayer}: Props): ReactElement {
    const open = (item: string) => setRoute({page, item})
    const player = useMemo(() => {
        if (page !== "players" || item === "") return undefined
        if (known && idOf(known.caller) === item) return known
        const caller = callerOf(item)
        return caller === undefined ? undefined : {caller}
    }, [page, item, known])

    switch (page) {
    case "notes":
        return <NotesView opened={item} onOpen={open}/>
    case "reports":
        return <ReportsView opened={item} onOpen={open}/>
    case "players":
        return <PlayersPage opened={player} onOpen={opened => opened === undefined ? open("") : openPlayer(opened)}/>
    case "graffiti":
        return <GraffitiView opened={item} onOpen={open}/>
    case "submissions":
        return <SubmissionsView opened={item} onOpen={open}/>
    case "evals":
        return <EvaluationsView opened={item} onOpen={open}/>
    }
}
