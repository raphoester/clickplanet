import {ReactNode, useCallback, useEffect, useMemo, useState} from "react"
import {authAdmin} from "./api.ts"
import {CLIENTS} from "./clients.ts"
import {FailureNotice} from "./components/FailureNotice.tsx"
import {Menu, Sidebar} from "./components/Menu.tsx"
import {ConnectPage} from "./connect/ConnectPage.tsx"
import {clearPending, pendingRequest} from "./connect/pending.ts"
import {HomePage} from "./home/HomePage.tsx"
import {ReplayPanel} from "./map/ReplayPanel.tsx"
import {ClipStatsPage} from "./clips/ClipStatsPage.tsx"
import {LabPage} from "./lab/LabPage.tsx"
import {OpenPlayer, Opened, PageId, titleOf} from "./navigation.ts"
import {RulesPanel} from "./ops/RulesPanel.tsx"
import {AntibotRulesPanel} from "./ops/AntibotRulesPanel.tsx"
import {BonusRulesPanel} from "./ops/BonusRulesPanel.tsx"
import {MissionRulesPanel} from "./ops/MissionRulesPanel.tsx"
import {CoinRulesPanel} from "./ops/CoinRulesPanel.tsx"
import {DiscordMembersPanel} from "./ops/DiscordMembersPanel.tsx"
import {SchedulePanel} from "./ops/SchedulePanel.tsx"
import {SeasonsPanel} from "./ops/SeasonsPanel.tsx"
import {TimelinePanel} from "./ops/TimelinePanel.tsx"
import {TitlesPanel} from "./ops/TitlesPanel.tsx"
import {callerOf, idOf} from "./players/caller.ts"
import {PlayersPage} from "./players/PlayersPage.tsx"
import {ReportsView} from "./reports/ReportsView.tsx"
import {GraffitiView} from "./graffiti/GraffitiView.tsx"
import {SubmissionsView} from "./submissions/SubmissionsView.tsx"
import {Callback} from "./signIn/callback.ts"
import {SignInCallback} from "./signIn/SignInCallback.tsx"
import {SignOutButton} from "./signIn/SignOutButton.tsx"
import {NotesView} from "./support/NotesView.tsx"
import {useCall} from "./useCall.ts"
import {useRoute} from "./useRoute.ts"
import {useWide} from "./useWide.ts"
import {PromoPage} from "./promo/PromoPage.tsx"
import {FlagsPage} from "./flags/FlagsPage.tsx"
import {readFlags, useListedFlags} from "./flags.ts"
import {VideosPage} from "./videos/VideosPage.tsx"

export function App({callback}: {callback: Callback | undefined}) {
    const [returning, setReturning] = useState(callback)
    const leaveCallback = useCallback(() => setReturning(undefined), [])

    if (returning !== undefined) {
        return <Page header={null}><SignInCallback callback={returning} onDone={leaveCallback}/></Page>
    }
    return <Operator/>
}

const whoAmI = (signal: AbortSignal) => authAdmin.whoAmI({}, {signal}).then(answer => answer.accountId)

function Operator() {
    const [operator, again] = useCall(whoAmI)
    const [request, setRequest] = useState(pendingRequest)
    const dismiss = useCallback(() => {
        clearPending()
        setRequest(undefined)
    }, [])
    // Back to the app, whatever the operator said: nothing of the request is left for this tab.
    const leave = useCallback((url: string) => {
        clearPending()
        window.location.assign(url)
    }, [])

    switch (operator.state) {
        case "loading":
            return <Page header={null}><p className="muted">Loading…</p></Page>
        case "failed":
            return <Page header={null}><FailureNotice failure={operator} onRetry={again}/></Page>
        case "done":
            if (request !== undefined) {
                return (
                    <Page header={<code className="mono muted" title="Your account">{operator.value}</code>}>
                        <ConnectPage request={request} auth={authAdmin} leave={leave} onDismiss={dismiss}/>
                    </Page>
                )
            }
            return <Console operator={operator.value} onSignedOut={again}/>
    }
}

// The signed-in page: the menu picks one page, and its title says which.
function Console({operator, onSignedOut}: {operator: string, onSignedOut: () => void}) {
    const [route, setRoute] = useRoute()
    const {page} = route
    const wide = useWide()
    // What the page that opened a player knew of it (its name, its row): the address bar keeps its id alone.
    const [known, setKnown] = useState<Opened | undefined>(undefined)
    // The pages name a flag opened since from the server's list: they draw again once it is read.
    useListedFlags()
    useEffect(() => {
        const reading = new AbortController()
        void readFlags(CLIENTS.flags, reading.signal)
        return () => reading.abort()
    }, [])

    // A report opens its player on the Players page, where every tool on it is. The player already open keeps its row.
    const openPlayer = useCallback((opened: Opened) => {
        setKnown(shown => shown !== undefined && idOf(shown.caller) === idOf(opened.caller) ? shown : opened)
        setRoute({page: "players", item: idOf(opened.caller)})
    }, [setRoute])

    // A page picked in the menu opens at its top: Players at its list, Reports with none open.
    const go = (to: PageId) => setRoute({page: to, item: ""})
    const fromRoute = useMemo(() => openedOf(route.item), [route.item])
    const player = page !== "players" || route.item === "" ? undefined
        : known !== undefined && idOf(known.caller) === route.item ? known : fromRoute

    return (
        <OpenPlayer.Provider value={openPlayer}>
            <Page
                menu={wide ? undefined : <Menu page={page} onGo={go}/>}
                sidebar={wide ? <Sidebar page={page} onGo={go}/> : undefined}
                header={
                    <>
                        <code className="mono muted" title="Your account">{operator}</code>
                        <SignOutButton onSignedOut={onSignedOut}/>
                    </>
                }
            >
                <h2 className="page-title">{titleOf(page)}</h2>
                {page === "home" && <HomePage onGo={go}/>}
                {page === "notes" && (
                    <NotesView opened={route.item} onOpen={id => setRoute({page: "notes", item: id})}/>
                )}
                {page === "reports" && (
                    <ReportsView opened={route.item} onOpen={id => setRoute({page: "reports", item: id})}/>
                )}
                {page === "players" && (
                    <PlayersPage
                        opened={player}
                        onOpen={opened => opened === undefined ? go("players") : openPlayer(opened)}
                    />
                )}
                {page === "graffiti" && (
                    <GraffitiView opened={route.item} onOpen={key => setRoute({page: "graffiti", item: key})}/>
                )}
                {page === "submissions" && (
                    <SubmissionsView opened={route.item} onOpen={id => setRoute({page: "submissions", item: id})}/>
                )}
                {page === "replay" && <ReplayPanel planet={CLIENTS.planet}/>}
                {page === "clips" && <ClipStatsPage publishing={CLIENTS.publishing}/>}
                {page === "lab" && <LabPage publishing={CLIENTS.publishing} auth={CLIENTS.auth} alerts={CLIENTS.alerts}/>}
                {page === "videos" && <VideosPage clips={CLIENTS.clips}/>}
                {page === "promo" && (
                    <PromoPage
                        promo={CLIENTS.promo} planet={CLIENTS.planet} bonuses={CLIENTS.bonuses} boxes={CLIENTS.boxes}
                        quizzes={CLIENTS.quizzes}
                    />
                )}
                {page === "flags" && <FlagsPage flags={CLIENTS.flags}/>}
                {page === "titles" && <TitlesPanel progression={CLIENTS.progression}/>}
                {page === "discord" && <DiscordMembersPanel alerts={CLIENTS.alerts}/>}
                {page === "rules" && <RulesPanel planet={CLIENTS.planet}/>}
                {page === "bonusRules" && (
                    <BonusRulesPanel bonuses={CLIENTS.bonuses} boxes={CLIENTS.boxes} quizzes={CLIENTS.quizzes}/>
                )}
                {page === "antibotRules" && <AntibotRulesPanel antibot={CLIENTS.antibot}/>}
                {page === "missionRules" && <MissionRulesPanel missions={CLIENTS.missions} flagMissions={CLIENTS.flagMissions}/>}
                {page === "coinRules" && <CoinRulesPanel coins={CLIENTS.coins}/>}
                {page === "schedule" && (
                    <SchedulePanel
                        gamemaster={CLIENTS.gamemaster} planet={CLIENTS.planet} antibot={CLIENTS.antibot}
                        bonuses={CLIENTS.bonuses} boxes={CLIENTS.boxes} quizzes={CLIENTS.quizzes}
                        missions={CLIENTS.missions}
                    />
                )}
                {page === "seasons" && (
                    <SeasonsPanel
                        gamemaster={CLIENTS.gamemaster} planet={CLIENTS.planet} antibot={CLIENTS.antibot}
                        bonuses={CLIENTS.bonuses} boxes={CLIENTS.boxes} quizzes={CLIENTS.quizzes}
                        missions={CLIENTS.missions}
                    />
                )}
                {page === "timeline" && <TimelinePanel gamemaster={CLIENTS.gamemaster} planet={CLIENTS.planet}/>}
            </Page>
        </OpenPlayer.Provider>
    )
}

// A player the address bar names, with nothing else known of it.
function openedOf(item: string): Opened | undefined {
    const caller = callerOf(item)
    return caller === undefined ? undefined : {caller}
}

type PageProps = {menu?: ReactNode, sidebar?: ReactNode, header: ReactNode, children: ReactNode}

function Page({menu, sidebar, header, children}: PageProps) {
    return (
        <div className="shell">
            {sidebar}
            <div className="page">
                <header className="top">
                    <div className="brand">
                        {menu}
                        <h1>Clickplanet backoffice</h1>
                    </div>
                    {header !== null && <div className="who">{header}</div>}
                </header>
                <main>{children}</main>
            </div>
        </div>
    )
}
