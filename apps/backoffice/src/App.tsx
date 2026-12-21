import {ComponentType, lazy, ReactNode, Suspense, useCallback, useEffect, useState} from "react"
import {authAdmin} from "./api.ts"
import {CLIENTS} from "./clients.ts"
import {FailureNotice} from "./components/FailureNotice.tsx"
import {Menu, Sidebar} from "./components/Menu.tsx"
import {ConnectPage} from "./connect/ConnectPage.tsx"
import {clearPending, pendingRequest} from "./connect/pending.ts"
import {HomePage} from "./home/HomePage.tsx"
import {ReplayPanel} from "./map/ReplayPanel.tsx"
import {OpenPlayer, Opened, PageId, Route, titleOf} from "./navigation.ts"
import {idOf} from "./players/caller.ts"
import {Callback} from "./signIn/callback.ts"
import {SignInCallback} from "./signIn/SignInCallback.tsx"
import {SignOutButton} from "./signIn/SignOutButton.tsx"
import {useCall} from "./useCall.ts"
import {useRoute} from "./useRoute.ts"
import {useWide} from "./useWide.ts"
import {readFlags, useListedFlags} from "./flags.ts"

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
                <Suspense key={page} fallback={<p className="muted" role="status">Loading…</p>}>
                    <CurrentPage route={route} setRoute={setRoute} known={known} openPlayer={openPlayer}/>
                </Suspense>
            </Page>
        </OpenPlayer.Provider>
    )
}

// Keep navigation available even when a deploy has replaced the bundle a tab was about to load.
function section<P extends object>(load: () => Promise<{default: ComponentType<P>}>) {
    return lazy(() => load().catch(error => {
        console.error("Could not load a backoffice page", error)
        return {default: PageUnavailable}
    }))
}

function PageUnavailable() {
    return (
        <div className="notice" role="alert">
            <p>This page could not load. Reload to try again.</p>
            <button type="button" className="button" onClick={() => window.location.reload()}>Reload</button>
        </div>
    )
}

const Moderation = section(() => import("./pages/Moderation.tsx"))
const Clips = section(() => import("./pages/Clips.tsx"))
const Operations = section(() => import("./pages/Operations.tsx"))

type CurrentPageProps = {
    route: Route
    setRoute: (route: Route) => void
    known?: Opened
    openPlayer: (opened: Opened) => void
}

function CurrentPage({route, setRoute, known, openPlayer}: CurrentPageProps) {
    const {page, item} = route
    switch (page) {
    case "home":
        return <HomePage onGo={page => setRoute({page, item: ""})}/>
    case "replay":
        return <ReplayPanel planet={CLIENTS.planet}/>
    case "notes":
    case "reports":
    case "players":
    case "graffiti":
    case "submissions":
    case "decisions":
        return <Moderation page={page} item={item} setRoute={setRoute} known={known} openPlayer={openPlayer}/>
    case "clips":
    case "lab":
    case "videos":
        return <Clips page={page}/>
    default:
        return <Operations page={page} item={item} setRoute={setRoute}/>
    }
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
