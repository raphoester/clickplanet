import '@clickplanet/net/diag.ts'
import {createRoot} from 'react-dom/client'
import {StrictMode} from "react"
import './tokens.css'
import './index.css'

import type {Config} from "@clickplanet/net/transport.ts"
import {Code, ConnectError, type Interceptor} from "@connectrpc/connect"
import {gameClients} from "./backends/clients.ts"
import {PlanetBackend} from "./backends/planetBackend.ts"
import {QuizzesBackend} from "./backends/quizzesBackend.ts"
import {BoxesBackend} from "./backends/boxesBackend.ts"
import {NoSession, SessionProvider} from "./backends/session.ts"
import {localTokenStore, SessionClient, turnstileAttester} from "./backends/turnstileSession.ts"
import {ChatServiceBackend} from "./backends/chatBackend.ts"
import {FakeBackend} from "./backends/fakeBackend.ts"
import {loadBorders, loadProvinces} from "@clickplanet/globe/borderField.ts"
import {boardNamed, boardOf, FIRST_BOARD} from "./app/viewer/boards.ts"
import {BoardChanges} from "./backends/boards.ts"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {scaleOf} from "@clickplanet/globe/domain/boardScale.ts"
import {landmassNamesOf, provinceNamesOf} from "./i18n/load.ts"
import {named} from "./i18n/named.ts"
import {chatterNamed, chatterNameplateOf, FakeChatBackend, OWN_GUEST_NAME} from "./backends/fakeChatBackend.ts"
import {FAKE_YOU} from "./backends/fakeAccounts.ts"
import {FakeGifs} from "./backends/fakeGifs.ts"
import {KlipyGifs} from "./backends/klipyGifs.ts"
import {FakePresenceBackend} from "./backends/fakePresenceBackend.ts"
import {FakeBadges} from "./backends/fakeBadges.ts"
import {FakeNameplates} from "./backends/fakeNameplates.ts"
import {FakeCosmetics} from "./backends/fakeCosmetics.ts"
import {ConnectCosmetics} from "./backends/cosmeticsBackend.ts"
import {useCosmetics} from "./app/cosmetics/cosmeticsStore.ts"
import {cosmeticReturnOf, visitFromCosmetics, withoutCosmeticReturn} from "./app/cosmetics/cosmeticReturn.ts"
import {FakeCrowd} from "./backends/fakeCrowd.ts"
import {FakeMissionsBackend} from "./backends/fakeMissionsBackend.ts"
import {FakeCoinsBackend} from "./backends/fakeCoinsBackend.ts"
import {closedOf} from "./domain/debrief.ts"
import {groundsHit} from "@clickplanet/globe/domain/blast.ts"
import {battleCommands, FakeTurnBackend, seasonRunningAt} from "./backends/fakeTurnBackend.ts"
import {ConnectTurnBackend} from "./backends/turnBackend.ts"
import {API_BASE_URL} from "./backends/apiAddress.ts"
import {ConnectionHealth, connectionInterceptor, followBrowser} from "@clickplanet/net/connection.ts"
import {Restarts, restartInterceptor} from "@clickplanet/net/restarts.ts"
import {FakeStandingsBackend} from "./backends/fakeStandingsBackend.ts"
import {ConnectStandingsBackend} from "./backends/standingsBackend.ts"
import {FakeSupportBackend} from "./backends/fakeSupportBackend.ts"
import {ConnectSupportBackend} from "./backends/supportBackend.ts"
import {loadPointGeometryData} from "@clickplanet/globe/points.ts"
import type {Globe} from "./app/viewer/globe.ts"
import PlayScreen, {Backends} from "./app/play/PlayScreen.tsx"
import {ConnectAccountBackend} from "./backends/accountBackend.ts"
import {ConnectPlayerBackend, nameHolder} from "./backends/playerBackend.ts"
import {ConnectProgressionBackend} from "./backends/progressionBackend.ts"
import {PlayerCards} from "./backends/playerCards.ts"
import {ConnectMissionsBackend} from "./backends/missionsBackend.ts"
import {ConnectCoinsBackend} from "./backends/coinsBackend.ts"
import {AccountStore} from "./app/account/accountStore.ts"
import {useBadges} from "./app/badges/badgesStore.ts"
import {rememberSignIn} from "./app/account/rememberedSignIn.ts"
import SignInGate from "./app/account/SignInGate.tsx"
import {useShop} from "./app/shop/shopStore.ts"
import {callbackOf, CALLBACK_PATH} from "./domain/signInCallback.ts"
import {ConnectClipsBackend} from "./backends/clipsBackend.ts"
import {ConnectEmailKeyBackend, ConnectEmailsBackend} from "./backends/emailsBackend.ts"
import {FakeEmailsBackend} from "./backends/fakeEmailsBackend.ts"
import {FakePushAsks} from "./backends/fakePushAsks.ts"
import {useNews} from "./app/news/newsStore.ts"
import {useGuides} from "./app/guides/guidesStore.ts"
import {ConnectPushAsks} from "./backends/pushAsksBackend.ts"
import {FakeClipsBackend} from "./backends/fakeClipsBackend.ts"
import {FakePromoBackend} from "./backends/fakePromoBackend.ts"
import {ConnectPromoBackend} from "./backends/promoBackend.ts"
import {FakeAccountBackend} from "./backends/fakeAccountBackend.ts"
import {SHARE_FLAG_PARAM, sharedCountry, sharedFlagCode, withoutSharedFlag} from "./domain/shareCard.ts"
import {linkedShot, withoutLinkedShot} from "./domain/linkedShot.ts"
import {discordJoinAsked, withoutDiscordJoin} from "./domain/discordJoin.ts"
import {decideFrontGuide, enterFrontGuide, FrontGuide} from "./app/frontGuide.ts"
import {TakesReader} from "./backends/progression.ts"
import {NO_ACCOUNT_GUIDES} from "./backends/guides.ts"
import {ConnectGuidesBackend} from "./backends/guidesBackend.ts"
import {useCountry} from "./app/countryStore.ts"
import {
    firstLanding,
    Landing,
    landingOf,
    RECRUITER_PARAM,
    recruiterNameOf,
    Recruiters,
    SOURCE_TAG_PARAM,
    withoutLanding,
} from "./domain/landing.ts"
import {handedReferrer, localLandingStore} from "./backends/landingStore.ts"
import {ConnectAlertsBackend} from "./backends/alertsBackend.ts"
import {FakeAlertsBackend} from "./backends/fakeAlertsBackend.ts"
import {DiscordAlerts} from "./app/alerts/discordAlerts.ts"
import {ConnectAntibotBackend} from "./backends/antibotBackend.ts"
import {FakeAntibotBackend} from "./backends/fakeAntibotBackend.ts"
import {ConnectRecentHistory} from "./backends/recentHistory.ts"
import {ConnectLossRecaps} from "./backends/lossRecaps.ts"
import {FakeLossRecaps} from "./backends/fakeLossRecaps.ts"
import {FakeRecentHistory} from "./backends/fakeRecentHistory.ts"
import {FakeShownNames} from "./backends/fakeShownNames.ts"
import {languageInterceptor} from "./backends/language.ts"
import {pageLanguage, speakChosenLanguage} from "./i18n/start.ts"
import {ConnectFlagsBackend} from "./backends/flagsBackend.ts"
import {FakeFlagsBackend, NameRefusal} from "./backends/fakeFlagsBackend.ts"
import {FakeFlagSubmissions} from "./backends/fakeFlagSubmissions.ts"
import {ConnectFlagSubmissions} from "./backends/flagSubmissionsBackend.ts"
import {paintFakeFlag, pictureOfUpload} from "./backends/fakeFlagPictures.ts"
import type {RejectionReason} from "./domain/flagSubmissions.ts"
import {afterFirstRead} from "./app/flags/flagsStore.ts"
import {isOpenedCode} from "./domain/flags.ts"
import {shopReporter} from "./backends/journeyBackend.ts"
import {reportShopTo} from "./app/shop/journey.ts"
import {ConnectShop} from "./backends/shopBackend.ts"
import {FakeWallet} from "./backends/fakeWallet.ts"
import type {ShekelSaleName} from "./domain/wallet.ts"
import {ConnectWallet} from "./backends/walletBackend.ts"
import {useWallet} from "./app/wallet/walletStore.ts"
import {visitFromWallet, withoutWalletReturn} from "./app/wallet/walletReturn.ts"
import {FakeShop} from "./backends/fakeShop.ts"
import type {ShopRefusal} from "./backends/shop.ts"
import type {Plan} from "./domain/shop.ts"
import {shopReturnOf, withoutShopReturn} from "./domain/shopReturn.ts"
import {hasMailLink, mailLinkOf, MailOpens, withoutMailLink} from "./domain/mailLink.ts"
import {visitFromMail} from "./app/flags/mailVisit.ts"
import {useFlagForm} from "./app/flags/flagFormStore.ts"
import {returnFromShop, visitFromShop} from "./app/shop/shopReturn.ts"
import {pushOpenedOf, withoutPushOpened} from "./domain/pushAlert.ts"
import {WebPush} from "./app/alerts/webPush.ts"
import {browserPushOf, WORKER_PATH} from "./app/alerts/browserPush.ts"
import {pushWordsOf} from "./app/alerts/pushWords.ts"
import {PUSH_DEVICE} from "./app/alerts/usePushAsk.ts"
import {useFlags} from "./app/flags/flagsStore.ts"
import {translator} from "./i18n/page.ts"
import type {PushBackend} from "./backends/push.ts"
import type {PushAsks} from "./backends/pushAsks.ts"
import {lazily} from "./backends/lazily.ts"

// Strip the OAuth code and state from the URL before anything else can read or leak them.
const callback = callbackOf(new URL(window.location.href))
if (callback) window.history.replaceState(null, "", CALLBACK_PATH)

const page = new URL(window.location.href)
const walletVisit = visitFromWallet(page, callback?.kind === "code")
const cosmeticVisit = walletVisit ? undefined : visitFromCosmetics(page)
const shared = sharedCountry(page)
if (shared) useCountry.getState().choose(shared)
else chooseOnceListed(sharedFlagCode(page))
const shot = linkedShot(page)
const joinDiscord = discordJoinAsked(page)
const minigameTest = ["planeTest", "loopTest", "flagTest"].some((param) => page.searchParams.get(param) === "1")
const browserTakes = enterFrontGuide()
const NO_TAKES: TakesReader = {ownTakes: async () => undefined}
const speaking = speakChosenLanguage()
const seen = landingOf(page, handedReferrer() ?? document.referrer)
const recruiterName = recruiterNameOf(page)
const shopReturn = walletVisit || cosmeticVisit ? undefined : visitFromShop(page)
const mailLink = mailLinkOf(page)
const pushOpened = pushOpenedOf(page)
if (page.searchParams.has(SHARE_FLAG_PARAM) || page.searchParams.has(SOURCE_TAG_PARAM)
    || page.searchParams.has(RECRUITER_PARAM) || shot || joinDiscord || shopReturnOf(page)
    || page.searchParams.has("cosmeticOrder") || page.searchParams.has("shekels") || hasMailLink(page) || pushOpened !== undefined) {
    const clean = withoutWalletReturn(withoutCosmeticReturn(withoutShopReturn(page)))
    window.history.replaceState(null, "", withoutPushOpened(
        withoutMailLink(withoutDiscordJoin(withoutLinkedShot(withoutLanding(withoutSharedFlag(clean)))))))
}

// The page was opened by a tap on an attack alert (?push=<send>): told once.
function webPushOf(backend: PushBackend, asks: PushAsks): WebPush {
    const push = new WebPush({
        backend,
        browser: browserPushOf(window),
        asks,
        device: PUSH_DEVICE,
        language: () => translator().language,
        words: () => pushWordsOf(translator(), useFlags.getState().catalog.playableCodes()),
    })
    if (pushOpened !== undefined) push.opened(pushOpened).catch((e) => console.error("could not tell the alert was opened", e))
    const retell = () => push.retell().catch((e: unknown) => console.error("could not give the worker its words", e))
    afterFirstRead(() => {
        void retell()
        useFlags.subscribe((store, before) => {
            if (store.catalog !== before.catalog) void retell()
        })
    })
    return push
}

const connection = new ConnectionHealth()
followBrowser(connection, window)

// The page draws the board GetMap names at its boot, and reloads when an answer names another (backends/boards.ts).
const boards = new BoardChanges({reload: () => window.location.reload(), carries: (name) => boardNamed(name) !== undefined})

// A landmass id is a row of one board's borders, and a province id of its provinces: the page names them once its board
// is known, in its language.
function nameLandmasses(board: Promise<BoardAsset>) {
    void Promise.all([board, speaking]).then(async ([drawn, spoken]) => {
        spoken.nameLandmasses(await landmassNamesOf(drawn, spoken.language))
        named()
    }).catch((e) => console.error("could not read the names of the board's landmasses: they read as their countries", e))
    void Promise.all([board, speaking]).then(async ([drawn, spoken]) => {
        spoken.nameProvinces(await provinceNamesOf(drawn, spoken.language))
        named()
    }).catch((e) => console.error("could not read the names of the board's provinces: they read as their landmasses", e))
}

const localWorld = import.meta.env.DEV && import.meta.env.VITE_LOCAL_WORLD === "1" &&
    API_BASE_URL.startsWith("http://127.0.0.1:")

// The disposable API speaks HTTP/1.1. Put long-lived streams on separate
// loopback origins so they cannot occupy all six slots needed for reads.
// The local server has no Discord or push credentials.
const localTransport: Interceptor = next => req => {
    if (req.service.typeName === "alerts.v1.AlertsService") throw new ConnectError("Local session", Code.Unimplemented)
    if (!req.stream) return next(req)
    const endpoint = new URL(req.url)
    endpoint.hostname = req.service.typeName.split(".")[0] + ".localhost"
    return next({...req, url: endpoint.href})
}

const clientConfig: Config = {
    baseUrl: API_BASE_URL,
    timeoutMs: 10_000,
    interceptors: [
        ...(localWorld ? [localTransport] : []),
        connectionInterceptor(connection),
        restartInterceptor(new Restarts(() => window.location.reload())),
        languageInterceptor(speaking.then((translator) => translator.language)),
    ],
}
const clients = gameClients(clientConfig)

const holder: Recruiters = import.meta.env.DEV && import.meta.env.VITE_FAKE_BACKEND
    ? chatterNamed
    : nameHolder(clients.player)
const landing: Promise<Landing> = firstLanding(localLandingStore(), seen, recruiterName === undefined ? undefined : {
    name: recruiterName,
    accountOf: (name) => holder(name).catch((e) => {
        console.error("could not read who holds the name in the address", e)
        return undefined
    }),
})

const sitekey = import.meta.env.VITE_TURNSTILE_SITEKEY
const klipyKey: string | undefined = import.meta.env.VITE_KLIPY_KEY
const authClient = clients.auth
const attest = sitekey ? turnstileAttester(sitekey, "session") : async () => ""
const session: SessionProvider = sitekey || localWorld
    ? new SessionClient(authClient, attest, {store: localTokenStore(), landing})
    : new NoSession()

const root = createRoot(document.getElementById('root')!)

// Planet hears player's PlayerCreated over Redis, and player's outbox sends once a second.
const FAKE_GRANT_LANDS_MS = 1_200
// Alerts hears auth's DiscordJoinGranted over Redis, auth's outbox sends once a second, then alerts asks Discord.
const FAKE_JOIN_LANDS_MS = 1_500

// A flag opened since the build is known once the page reads the list: its link plays it then, if it is open.
function chooseOnceListed(code: string | undefined) {
    if (code === undefined || !isOpenedCode(code)) return
    const linked = useCountry.getState().country.code
    afterFirstRead((catalog) => {
        const {country, choose} = useCountry.getState()
        if (catalog.playable(code) && country.code === linked) choose({code})
    })
}

function nameRefusedWords(name: string, refused: NameRefusal): string {
    switch (refused) {
        case "empty":
        case "too long":
            return "a flag's name is 1 to 40 characters"
        case "taken":
            return `another flag is named ${name.trim()}, whatever its case`
    }
}

function start(backends: Backends, mailOpens: MailOpens | undefined, front: Promise<FrontGuide>) {
    // A real page cannot expose the legacy buy actions before the mode has loaded.
    useWallet.setState({mode: "loading"})
    void speaking.then(() => root.render(
        <StrictMode>
            <SignInGate callback={callback} account={backends.account}>
                <PlayScreen linkedShot={shot}
                            front={front}
                            cosmeticVisit={cosmeticVisit}
                            shopReturn={shopReturn}
                            walletVisit={walletVisit}
                            mailOpens={mailOpens}
                            afterSignIn={callback?.kind === "code"}
                            backends={backends}/>
            </SignInGate>
        </StrictMode>,
    ))
}

const COME_BACK_KEY = "clickplanet-fake-come-back"

if (import.meta.env.DEV && import.meta.env.VITE_FAKE_BACKEND) {
    // `?fakeBoard=earth-2` plays another board the page carries, to measure it (docs/boards.md); earth-1 otherwise.
    const played = boardOf(new URLSearchParams(window.location.search).get("fakeBoard") ?? FIRST_BOARD)
    const borders = loadBorders(played.urls.borders)
    const provinces = loadProvinces(played, borders)
    // Past the page's own write as it closes.
    const away = window.sessionStorage.getItem(COME_BACK_KEY)
    if (away !== null) {
        window.sessionStorage.removeItem(COME_BACK_KEY)
        const lastPlayed = new Map([[useCountry.getState().country.code, Date.now() - Number(away) * 3_600_000]])
        useGuides.setState(({marks}) => ({marks: new Map(marks).set("flagPlayed", lastPlayed)}))
    }
    const fake = new FakeBackend(100, {
        board: played,
        boards,
        tilePositions: () => loadPointGeometryData(played).then((data) => data.positions),
        landmasses: () => Promise.all([borders, provinces]).then(([{assignment, codes}, {province, landmass}]) => ({
            landmasses: {assignment, count: codes.length},
            provinces: {assignment: province, count: landmass.length},
        })),
    })
    const board = boards.choose(() => fake.readBoard()).then(boardOf)
    nameLandmasses(board)
    const fakePresence = new FakePresenceBackend()
    const fakeCrowd = new FakeCrowd()
    const fakeAccount = new FakeAccountBackend(fakePresence)
    const shekelsDemo = page.searchParams.get("directShop") !== "1"
    const demoCountry = shekelsDemo ? page.searchParams.get("xsollaDemo") : null
    const xsollaDemo = demoCountry === "tr" ? "tr" : demoCountry === "1" ? "de" : undefined
    if (shekelsDemo) fakeAccount.offerSignIn(["google"])
    const fakeEmails = new FakeEmailsBackend()
    const fakePushAsks = new FakePushAsks()
    const account = new AccountStore(fakeAccount, fakeAccount, fakeAccount, new NoSession(), {
        navigate: (url) => {
            // Complete the simulated provider trip in place, keeping the in-memory game and the demo switch.
            const back = shekelsDemo && callbackOf(new URL(url, window.location.origin))
            if (back && back.kind === "code") void account.completeSignIn(back.code, back.state)
            else window.location.assign(url)
        },
        remember: rememberSignIn,
        claimFlag: () => fake.claimFlag(),
        language: pageLanguage(),
        optOutOfEmails: () => fakeEmails.setEmailsOn(false),
    })
    const fakeAlerts = new FakeAlertsBackend(async () => (await fakeAccount.me()).linked.length > 0, FAKE_JOIN_LANDS_MS)
    const alerts = new DiscordAlerts(fakeAlerts, () => account.connectDiscord(), joinDiscord)
    const fakeClips = new FakeClipsBackend()
    const fakeFlags = new FakeFlagsBackend(paintFakeFlag)
    fakeFlags.listenForClosed((closed) => fake.closeFlags(closed))
    const fakeSubmissions = new FakeFlagSubmissions(fakeFlags, async () => (await fakeAccount.me()).linked.length > 0, pictureOfUpload)
    const fakeShop = new FakeShop(fakeFlags, fakeSubmissions, async () => (await fakeAccount.me()).linked.length > 0, window.location.origin)
    const fakePromo = new FakePromoBackend()
    const fakeMissions = new FakeMissionsBackend(fake)
    const fakeCoins = new FakeCoinsBackend(fakeMissions, fake, fakePresence, fakeSubmissions)
    const endDayAt = (endedAt: number) => {
        const today = fakeTurn.today()
        if (!today) return "no day runs"
        const round = fakeStandings.closeRound(today.roundId)
        const debrief = fakeTurn.endDay(endedAt)
        if (debrief) fakeChat.announceRound(closedOf(debrief, round))
        return `day ${today.number} is over`
    }
    // As the gamemaster: a battle ends the day at its start, and scoring's debrief of it comes after the turn.
    const endDayAfterTurn = (since: number) => setTimeout(() => endDayAt(since), 1000)
    Object.assign(window, {
        fakeBackend: fake,
        connection,
        askPush: () => {
            useNews.getState().tellAttack()
            return "your flag is under attack: the push ask follows its moment, until it is answered"
        },
        // As the alerts module's payload, handed to the service worker's own alert code: no push service is involved.
        pushAttack: async (tiles = 240, ground = "us") => {
            if (!("serviceWorker" in navigator) || Notification.permission !== "granted") {
                return "turn the attack alerts on first: Yes on the card, or the switch in Settings"
            }
            await navigator.serviceWorker.register(WORKER_PATH)
            const victim = useCountry.getState().country.code
            const alert = {
                kind: "attack", send: `fake-${Date.now()}`, victim, attacker: victim === "gb" ? "fr" : "gb", tiles, ground,
                lat: 40.42, lon: -100, zoom: 3,
            }
            ;(await navigator.serviceWorker.ready).active?.postMessage(alert)
            return `the service worker shows the alert of send ${alert.send}; subscribed: ${fakeAlerts.browsers.size}`
        },
        freezeMap: () => {
            fake.freeze(true)
            return "the map is frozen: every click is refused"
        },
        thawMap: () => {
            fake.freeze(false)
            return "the map takes play again"
        },
        unlimitEnclosures: (on = true) => {
            fake.unlimitEnclosures(on)
            return on ? "enclosures are unlimited: enclose is on, and spends nothing" : "enclosures are spent again"
        },
        encloseOff: (off = true) => {
            fake.turnEnclosuresOff(off)
            return off ? "enclosures are off: no slot, and an enclose click closes nothing" : "enclosures are on again"
        },
        rallyOff: (off = true) => {
            fake.turnRalliesOff(off)
            return off ? "rallies are off: no slot, and a call is refused with the rally kept" : "rallies are on again"
        },
        spreadOff: (off = true) => {
            fake.turnSpreadsOff(off)
            return off ? "spreads are off: no slot, and a click with spread on takes its tile alone" : "spreads are on again"
        },
        unlimitSpreads: (on = true, rings = 2) => {
            fake.unlimitSpreads(on, on ? rings : 1)
            return on ? `spreads are unlimited: spread is on, reaches ${rings} rings and spends nothing` : "spreads are spent again"
        },
        playGates: (on = true) => {
            fake.playGates(on)
            return on
                ? "the gates are on: enclose unlocks at level 4 and the bomb at 5, and the page plays level 0"
                : "the gates are off: every kind is open"
        },
        playReach: (on = true) => {
            fake.playReach(on)
            return on ? "the reach plays: the bridges are drawn and the front rung" : "the reach stops"
        },
        lockFlags: () => {
            fake.lockFlags(true)
            return "the flags are locked: no change of country"
        },
        openFlags: () => {
            fake.lockFlags(false)
            return "the flags may change again"
        },
        openFlag: async (name = "Bavaria", days = 30) => {
            const opened = await fakeFlags.open(name, days)
            return "code" in opened
                ? `${name} is open as ${opened.code} for ${days} days: pick it, and its tiles wear its picture`
                : nameRefusedWords(name, opened.refused)
        },
        addTime: (code: string, days = 30) => {
            switch (fakeFlags.addTime(code, days)) {
                case "longer":
                    return `${code} ends ${days} days later`
                case "reopened":
                    return `${code} is open again for ${days} days, with the land it still holds and its holder`
                case "taken":
                    return `${code} was removed, and a new flag took its name: rename one of them first`
                case "unknown":
                    return `no flag ${code}: openFlag(name) answers one`
            }
        },
        endFlag: (code: string) => fakeFlags.end(code)
            ? `${code}'s time ended: its players pick another flag, and any player may claim it from the flag picker's search`
            : `no open flag ${code}: openFlag(name) answers one`,
        claimElsewhere: (code: string) => fakeFlags.claimElsewhere(code)
            ? `another player claimed ${code}: it is open again, and it left your flags`
            : `no flag ${code} whose time ended: endFlag(code) ends one`,
        renewingElsewhere: (code: string, on = true) => fakeShop.renewElsewhere(code, on),
        approveSubmission: () => fakeSubmissions.approve(),
        rejectSubmission: (reason?: RejectionReason, note?: string) => fakeSubmissions.reject(reason, note),
        grantCredit: (period?: Plan) => fakeSubmissions.grantCredit(period),
        openSubmission: (days?: number) => fakeSubmissions.open(days),
        refuseSubmissions: (refusal?: Parameters<typeof fakeSubmissions.refuse>[0]) => fakeSubmissions.refuse(refusal),
        shopOff: () => fakeShop.turn(false),
        shopOn: () => fakeShop.turn(true),
        refuseCheckouts: (refusal?: ShopRefusal) => fakeShop.refuse(refusal),
        startSale: (minutes = 60, percentOff = 50, name?: ShekelSaleName) => {
            if (shekelsDemo) {
                const said = fakeWallet.startSale(minutes, percentOff, name)
                useWallet.getState().refreshCatalog()
                return said
            }
            const said = fakeShop.sell(minutes, percentOff)
            useShop.getState().refresh()
            return said
        },
        endSale: () => {
            if (shekelsDemo) {
                const said = fakeWallet.endSale()
                useWallet.getState().refreshCatalog()
                return said
            }
            const said = fakeShop.endSale()
            useShop.getState().refresh()
            return said
        },
        removeFlag: (code: string, note = "It broke the game's rules.") => fakeFlags.remove(code, note)
            ? `${code} is removed: its players pick another flag, its land stays, nobody may pay for it, its holder reads the note, and addTime(code) brings it back`
            : `no flag ${code} to remove, or no note: openFlag(name) answers one`,
        renameFlag: (code: string, name: string) => {
            const renamed = fakeFlags.rename(code, name)
            switch (renamed) {
                case "renamed":
                    return `${code} is ${name.trim()} now, on every page`
                case "unknown":
                    return `no flag ${code}: openFlag(name) answers one`
                case "empty":
                case "too long":
                case "taken":
                    return nameRefusedWords(name, renamed)
            }
        },
        offerMove: (country = "gb-wls", tiles?: number) => {
            const offer = fake.offerMove(country, tiles)
            return `${offer.countryId} offers to take your ${offer.tiles} tiles`
        },
        announceMove: (name = "Raph", country = "gb-wls", tiles = 1240) => {
            fakeChat.announceMove({name, country, tiles})
            return `the World's chat says ${name} moved ${tiles} tiles to ${country}`
        },
        comeBack: (hours = 8) => {
            window.sessionStorage.setItem(COME_BACK_KEY, String(hours))
            window.location.reload()
            return `back after ${hours} hours away`
        },
        crowd: (players = 50, tile = fake.lastClicked) => {
            void fake.crowd(fakeCrowd.accounts(players), tile)
            return players === 0 ? "the crowd went home" : `${players} named players click around tile ${tile}: crowd(0) sends them home`
        },
        giveBomb: () => {
            const globe = (window as {clickplanetGlobe?: Globe}).clickplanetGlobe
            if (!globe) return "the globe is not loaded yet"
            globe.takeReward(fake.grantBomb())
            return "💣 in your inventory — aim it from there"
        },
        giveVirus: () => {
            const globe = (window as {clickplanetGlobe?: Globe}).clickplanetGlobe
            if (!globe) return "the globe is not loaded yet"
            globe.takeReward(fake.grantBonus("virus"))
            return "a virus in your inventory — aim it at an enemy tile with no shield"
        },
        giveMine: () => {
            const globe = (window as {clickplanetGlobe?: Globe}).clickplanetGlobe
            if (!globe) return "the globe is not loaded yet"
            globe.takeReward(fake.grantBonus("mine"))
            return "a mine in your inventory — lay it on a tile of your flag"
        },
        giveRally: () => {
            const globe = (window as {clickplanetGlobe?: Globe}).clickplanetGlobe
            if (!globe) return "the globe is not loaded yet"
            globe.takeReward(fake.grantBonus("rally"))
            return "a rally in your inventory — call it anywhere on the globe"
        },
        enemyRally: async () => await fake.callEnemyRally()
            ? "another flag called a rally on your land"
            : "the map is not read yet",
        tripMine: () => fake.tripMine()
            ? "an enemy took one of your mines"
            : "lay a mine first",
        giveTrap: () => {
            const globe = (window as {clickplanetGlobe?: Globe}).clickplanetGlobe
            if (!globe) return "the globe is not loaded yet"
            globe.takeReward(fake.grantBonus("trap"))
            return "a trap in your inventory — lay it on a tile of your flag"
        },
        tripTrap: () => fake.tripTrap()
            ? "an enemy took one of your traps, and lost 10 clicks"
            : "lay a trap first",
        enemyTrap: () => {
            const tile = fake.enemyTrap()
            return tile === undefined ? "the map is not read yet" : `another flag laid a trap on tile ${tile}: take it`
        },
        giveBox: () => {
            fake.offerBox()
            return "a box is flying round the globe — catch it"
        },
        giveQuiz: () => {
            fake.offerQuiz()
            return "a quiz is up — press it, then you have 8 seconds"
        },
        giveBonus: (kind: Parameters<typeof fake.grantBonus>[0]) => {
            const globe = (window as {clickplanetGlobe?: Globe}).clickplanetGlobe
            if (!globe) return "the globe is not loaded yet"
            globe.takeReward(fake.grantBonus(kind))
            return `${kind} in your inventory — switch it on from there`
        },
        giveTitle: (id?: string) => fakePresence.earnTitle(id)
            ? "a title is unlocked"
            : "no page listens: a guest earns no title, signIn() first",
        giveXp: (xp = 500, source?: Parameters<typeof fakePresence.giveXp>[1]) => {
            const {level, heard} = fakePresence.giveXp(xp, source)
            if (heard) return `level ${level.level} reached`
            return `${level.xp} XP at level ${level.level}: a signed-in page shows the gain on its XP bar`
        },
        finishMissions: () => {
            fakeMissions.prime()
            return "every mission is one tile from done: take a tile for your flag to finish and get them"
        },
        giveCoins: (coins = 200) => {
            fakeCoins.giveCoins(coins)
            return `${coins} coins given: a signed-in page reads them when it comes back in view`
        },
        playDays: (days = 7) => {
            fakeCoins.playDays(days)
            return `${days} days played: a signed-in page reads them when it comes back in view`
        },
        closeDay: () => endDayAt(Date.now()),
        closeBattle: () => {
            const round = fakeStandings.closeBattle()
            const debrief = fakeTurn.endBattleRound(round.roundId, round.times, round.endedAt, false)
            fakeChat.announceRound(closedOf(debrief, round))
            return `battle ${debrief.number} is closed`
        },
        closeFinale: () => {
            const round = fakeStandings.closeBattle()
            const battle = fakeTurn.endBattleRound(round.roundId, round.times, round.endedAt, true)
            fakeChat.announceRound(closedOf(battle, round))
            const season = fakeTurn.endSeason(round.roundId, battle)
            if (season) fakeChat.announceChampion(closedOf(season, round))
            return "the Final Battle is closed, and the season with it"
        },
        startBattle: (minutes = 120, description?: string, times = 3) => {
            const since = Date.now()
            const endsAt = since + minutes * 60_000
            const entryId = crypto.randomUUID()
            fakeStandings.openBattle(entryId, since, times)
            fakeTurn.startBattle(entryId, since, endsAt, description, times)
            endDayAfterTurn(since)
            return `a battle is on, at ×${times}`
        },
        startFinale: (description?: string, times = 3) => {
            const since = Date.now()
            const roundId = fakeTurn.startFinale(since, description, times)
            fakeStandings.openBattle(roundId, since, times)
            endDayAfterTurn(since)
            return `the final battle is on, at ×${times}`
        },
        finishBattle: () => {
            const roundId = fakeTurn.moveBattleEnd(Date.now() + 30_000)
            if (roundId === undefined) return "no battle plays"
            fake.finishArena(roundId)
            return "the battle's arena finished: the map is frozen, and endBattle() ends it as the gamemaster does 30 s later"
        },
        endBattle: () => {
            fake.closeArena()
            fakeTurn.endBattle()
            return "the battle is over: closeBattle() or closeFinale() sends its results"
        },
        offerSignIn: () => {
            fakeAccount.offerSignIn()
            void account.load()
            return "a guest is offered to sign in: run out of clicks, then signIn() finishes a sign-in"
        },
        signIn: (name = "Nova") => {
            void account.completeSignIn(name, "").then(() => {
                const state = account.state()
                if (state.kind === "ready" && state.guestLinked) setTimeout(() => fake.grantBonus("refill"), FAKE_GRANT_LANDS_MS)
            })
            return `signed in as ${name}: sign out from your profile (You, at the foot of the rail)`
        },
        giveClip: (headline?: string) => {
            const clip = fakeClips.giveClip(headline)
            return `"${clip.title}" names you: signIn() reads it now, or come back to this tab 10 minutes after the last read`
        },
        missDays: (days = 1) => {
            const {streak, freezesHeld} = fakePresence.missDays(days)
            useBadges.getState().expire(FAKE_YOU)
            return streak > 0
                ? `a day later: ${days} missed, kept by freezes; streak ${streak}, ${freezesHeld} freezes left`
                : `a day later: ${days} missed, more than the freezes held; the streak broke, ${freezesHeld} freezes kept`
        },
        giveFreezes: (freezes = 1) => `${fakePresence.giveFreezes(freezes)} freezes held: missDays() uses them`,
    })

    const linkedAccount = () => {
        const state = account.state()
        return state.kind === "ready" && state.me.linked.length ? FAKE_YOU : undefined
    }
    const fakeSupport = new FakeSupportBackend()
    const fakeAntibot = new FakeAntibotBackend()
    const season = seasonRunningAt(Date.now())
    const fakeTurn = new FakeTurnBackend(season)
    const fakeCosmetics = new FakeCosmetics(linkedAccount, window.location.origin, season)
    const fakeChat = new FakeChatBackend({
        linkedAccount,
        ownsEmotePack: async pack => (await fakeCosmetics.getMyCosmetics()).owned.some(item => item.itemId === pack && item.slot === "emotes"),
    })
    Object.assign(window, {fakeChat, fakeSupport, fakePromo, fakeAntibot})
    fakeShop.directCheckout = fakeCosmetics.directCheckout = !shekelsDemo
    const fakeWallet = new FakeWallet(shekelsDemo, linkedAccount, (buyer, spend, onRejected) => {
        if (buyer !== FAKE_YOU || buyer !== linkedAccount()) return false
        if (spend.sku === "freeze") return fakePresence.grantFreezes(1) === 1
        if (spend.target) return fakeShop.grantTime(spend.sku.slice(5) as Plan, spend.target, () => linkedAccount() === buyer, onRejected)
        return fakeCosmetics.grant(buyer, spend.sku)
    }, useWallet.getState().refresh, xsollaDemo, fakePresence)
    if (shekelsDemo) Object.assign(window, {fakeWallet, wallet: useWallet.getState})
    Object.assign(window, {fakeCosmetics, cosmetics: useCosmetics.getState})
    Object.assign(window, battleCommands(fakeTurn))
    const fakeStandings = new FakeStandingsBackend(undefined, undefined, undefined, played.tiles)
    const fakeBadges = new FakeBadges([fakePresence, fakeStandings, fakeCrowd])
    const fakeNameplates = new FakeNameplates([fakeAccount, fakePresence, {nameplateOf: chatterNameplateOf}, fakeStandings, fakeCrowd])
    Object.assign(window, {fakeBadges, fakeNameplates})
    const clicker = fakePresence.counting(fakeMissions.counting(fakeStandings.counting(fake)))
    fake.listenForBombs((drop) => void borders.then(({assignment, codes}) =>
        fakeChat.announceBomb(drop, drop.wave ? groundsHit(drop.wave, (tile) => codes[assignment[tile - 1] ?? 0]) : [])))
    fake.listenForMoves(({countryId, tiles}) => fakeChat.announceMove({
        name: fakeAccount.nameplateOf(FAKE_YOU)?.name ?? OWN_GUEST_NAME, country: countryId, tiles,
    }))
    fakeMissions.listenForFlagMissionsDone((flag, mission) => fakeChat.announceFlagMission(flag, mission))
    fake.listenForFortifications((fortification) => void Promise.all([borders, provinces]).then(([{codes}, {landmass}]) => {
        const of = landmass[fortification.province]
        fakeChat.announceFortify({
            ...fortification, landmass: of, ground: codes[of], tiles: fake.provinceTiles(fortification.province),
        }, scaleOf(played))
    }))

    start({
        board,
        sleepWorld: (asleep) => fake.sleepWorld(asleep),
        ownershipsGetter: fake,
        tileClicker: clicker,
        updatesListener: fake,
        bonusListener: fake,
        boxCatcher: fake,
        quizMaster: fake,
        bomber: fake,
        refiller: fake,
        shielder: fake,
        infector: fake,
        miner: fake,
        trapper: fake,
        rallier: fake,
        allegiance: fake,
        moveOffer: fake,
        arenaFinishes: fake,
        clickBudgetSource: fake,
        connection,
        chatBackend: fakeChat,
        presence: fakePresence,
        playerInfo: new PlayerCards(fakePresence, fakePresence),
        streaks: fakePresence,
        badges: fakeBadges,
        nameplates: fakeNameplates,
        cosmetics: fakeCosmetics,
        titles: fakePresence,
        warnings: fakeAntibot,
        tileHolders: fake,
        landmasses: fake,
        provinces: fake,
        turn: fakeTurn,
        standings: fakeStandings,
        support: fakeSupport,
        missions: fakeMissions,
        chargesRefresher: fake,
        grantRules: fake,
        sessions: {listenForSessions: () => () => {}},
        levels: fakeAccount,
        coins: fakeCoins,
        account,
        clips: fakeClips,
        emails: fakeEmails,
        promo: fakePromo,
        alerts,
        pushAsks: fakePushAsks,
        push: webPushOf(fakeAlerts, fakePushAsks),
        gifs: new FakeGifs(),
        recentHistory: new FakeRecentHistory(fake, () => borders.then(({assignment}) => assignment.length)),
        lossRecaps: new FakeLossRecaps(() => borders.then(({assignment}) => assignment.length)),
        shownNames: new FakeShownNames(fakeNameplates),
        landings: localLandingStore(),
        flags: fakeFlags,
        flagSubmissions: fakeSubmissions,
        guides: NO_ACCOUNT_GUIDES,
        takes: NO_TAKES,
        shop: fakeShop,
        wallet: fakeWallet,
        flagTest: page.searchParams.get("flagTest") === "1",
        loopTest: page.searchParams.get("loopTest") === "1",
        // "Stripe" is paid at once: the page comes back from it in place, since a load would forget the fakes.
        toCheckout: (url) => {
            const page = new URL(url)
            const cosmetic = cosmeticReturnOf(page)
            if (cosmetic) return useCosmetics.getState().returnFromCheckout(cosmetic)
            const back = visitFromShop(page, null)
            if (back) {
                useFlagForm.getState().close()
                returnFromShop(back, fakeShop, account)
            } else window.location.assign(url)
        },
    }, visitFromMail(mailLink, fakeEmails), decideFrontGuide(browserTakes, NO_TAKES))
} else {
    reportShopTo(shopReporter(API_BASE_URL, session))
    const backend = new PlanetBackend(clients.clicks, 100, session, clients.bonuses, boards, clients.gamemaster)
    const board = boards.choose((signal) => backend.readBoard(signal)).then(boardOf)
    nameLandmasses(board)
    const quizzes = new QuizzesBackend(clients.quizzes, backend, backend, session)
    const boxes = new BoxesBackend(clients.boxes, backend, backend, session)
    const chatBackend = new ChatServiceBackend(clients.chat, session, clients.keepaliveChat, clients.cosmetics)
    const turn = new ConnectTurnBackend(clients.gamemaster)
    const player = new ConnectPlayerBackend(clients.player, session, clients.keepalivePlayer)
    const progression = new ConnectProgressionBackend(clients.progression, session, clients.freshProgression)
    const standings = new ConnectStandingsBackend(clients.scoring, session)
    const missions = new ConnectMissionsBackend(clients.missions, clients.flagMissions, session)
    const support = new ConnectSupportBackend(clients.support, session)
    const clips = new ConnectClipsBackend(clients.clips, session)
    const emails = new ConnectEmailsBackend(clients.emails, session)
    const promo = new ConnectPromoBackend(clients.promo)
    const antibot = new ConnectAntibotBackend(clients.antibot, session)
    const account = new AccountStore(new ConnectAccountBackend(authClient, attest, landing), player, progression, session, {
        navigate: (url) => window.location.assign(url),
        remember: rememberSignIn,
        claimFlag: () => backend.claimFlag(),
        language: pageLanguage(),
        optOutOfEmails: () => emails.setEmailsOn(false),
    })
    const alertsBackend = new ConnectAlertsBackend(clients.alerts, session)
    const alerts = new DiscordAlerts(alertsBackend, () => account.connectDiscord(), joinDiscord)
    const pushAsks = new ConnectPushAsks(authClient)

    start({
        board,
        sleepWorld: (asleep) => {
            backend.sleepWorld(asleep)
            boxes.sleepWorld(asleep)
            quizzes.sleepWorld(asleep)
        },
        ownershipsGetter: backend,
        tileClicker: backend,
        updatesListener: backend,
        bonusListener: backend,
        boxCatcher: boxes,
        quizMaster: quizzes,
        bomber: backend,
        refiller: backend,
        shielder: backend,
        infector: backend,
        miner: backend,
        trapper: backend,
        rallier: backend,
        allegiance: backend,
        moveOffer: backend,
        arenaFinishes: backend,
        clickBudgetSource: backend,
        connection,
        chatBackend,
        account,
        presence: player,
        playerInfo: new PlayerCards(player, progression),
        streaks: progression,
        badges: progression,
        nameplates: player,
        cosmetics: new ConnectCosmetics(clients.cosmetics, session),
        titles: progression,
        warnings: antibot,
        tileHolders: backend,
        landmasses: backend,
        provinces: backend,
        turn,
        standings,
        support,
        missions,
        chargesRefresher: backend,
        grantRules: backend,
        sessions: backend,
        levels: progression,
        coins: new ConnectCoinsBackend(clients.coins, session),
        clips,
        emails,
        promo,
        alerts,
        pushAsks,
        push: webPushOf(alertsBackend, pushAsks),
        gifs: klipyKey ? new KlipyGifs(klipyKey) : undefined,
        recentHistory: new ConnectRecentHistory(clients.clicks),
        lossRecaps: new ConnectLossRecaps(clients.clicks, session),
        shownNames: clips,
        landings: localLandingStore(),
        flags: new ConnectFlagsBackend(clients.flags, clients.freshFlags),
        flagSubmissions: new ConnectFlagSubmissions({...clients.flags, useCredit: clients.shop.useCredit}, session),
        guides: new ConnectGuidesBackend(clients.guides, session),
        takes: progression,
        shop: new ConnectShop(clients.shop, session),
        wallet: new ConnectWallet(clients.wallet, session),
        toCheckout: (url) => window.location.assign(url),
        flagTest: page.searchParams.get("flagTest") === "1",
        loopTest: page.searchParams.get("loopTest") === "1",
        planeTest: page.searchParams.get("planeTest") === "1",
        minigames: minigameTest
            ? import("./backends/minigamesBackend.ts").then(({minigamesBackendOf}) => minigamesBackendOf(clientConfig, session))
            : lazily(() => import("./backends/minigamesBackend.ts").then(({minigamesBackendOf}) => minigamesBackendOf(clientConfig, session))),
        clashes: !minigameTest
            ? lazily(() => import("./backends/clashesBackend.ts").then(({clashesBackendOf}) => clashesBackendOf(clientConfig, session)))
            : undefined,
    }, visitFromMail(mailLink, new ConnectEmailKeyBackend(clients.emails)), decideFrontGuide(browserTakes, progression))
}
