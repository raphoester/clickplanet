import {afterEach, describe, expect, it, vi} from "vitest"
import {AccountBackend, AuthError, AuthFailure, Me, Provider} from "../../backends/account.ts"
import {ColoredProfile, NameColor, PlayerBackend, PlayerError, PlayerFailure, Profile, RenameTooSoonError} from "../../backends/player.ts"
import {TakesByCountry, ProgressionBackend, TitleDashboard} from "../../backends/progression.ts"
import {SessionProvider} from "../../backends/session.ts"
import {ChosenLanguage} from "../../i18n/languages.ts"
import {AccountStore} from "./accountStore.ts"
import {useBadges} from "../badges/badgesStore.ts"

type Fake = {[K in keyof AccountBackend]: ReturnType<typeof vi.fn>}

function fakeBackend(offered: Provider[] = ["google", "discord"], me: Me = {linked: []}): Fake {
    return {
        signInOptions: vi.fn(async () => offered),
        me: vi.fn(async () => me),
        startSignIn: vi.fn(async (provider: Provider) => `https://${provider}.example/authorize`),
        completeSignIn: vi.fn(async () => "signedIn" as const),
        startEmailSignIn: vi.fn(async () => undefined),
        completeEmailSignIn: vi.fn(async () => "signedIn" as const),
        signOut: vi.fn(async () => undefined),
        signOutEverywhere: vi.fn(async () => undefined),
        deleteAccount: vi.fn(async () => undefined),
    }
}

type FakePlayer = {[K in keyof PlayerBackend]: ReturnType<typeof vi.fn>}

function fakePlayer(name = "", color = NameColor.UNSPECIFIED): FakePlayer {
    return {
        profile: vi.fn(async (): Promise<ColoredProfile> => ({accountId: "account-1", name, color})),
        setName: vi.fn(async (name: string): Promise<Profile> => ({accountId: "account-1", name})),
        setColor: vi.fn(async (color: NameColor): Promise<NameColor> => color),
        setLanguage: vi.fn(async () => undefined),
    }
}

type FakeProgression = {[K in keyof ProgressionBackend]: ReturnType<typeof vi.fn>}

function fakeProgression(): FakeProgression {
    return {
        titles: vi.fn(async (): Promise<TitleDashboard> => ({wearable: [], tracks: []})),
        takesByCountry: vi.fn(async (): Promise<TakesByCountry> => ({playsFor: [], playsAgainst: []})),
        wearTitle: vi.fn(async () => undefined),
    }
}

const refusing = (failure: AuthFailure) => async () => {
    throw new AuthError(failure)
}

const refusingName = (failure: PlayerFailure) => async () => {
    throw new PlayerError(failure)
}

function setup(
    backend: Fake,
    player: FakePlayer = fakePlayer(),
    progression: FakeProgression = fakeProgression(),
    language: ChosenLanguage = {language: "en", picked: false},
) {
    const session: SessionProvider = {token: vi.fn(async () => "token"), held: vi.fn(() => "token"), identity: vi.fn(async () => "token"), heldIdentity: vi.fn(() => "token"), invalidate: vi.fn()}
    const navigate = vi.fn()
    const remember = vi.fn()
    const claimFlag = vi.fn(async () => undefined)
    const optOutOfEmails = vi.fn(async () => undefined)
    const store = new AccountStore(
        backend as unknown as AccountBackend, player as unknown as PlayerBackend, progression as unknown as ProgressionBackend, session,
        {navigate, remember, claimFlag, language, optOutOfEmails})
    return {store, session, navigate, remember, claimFlag, optOutOfEmails, player, progression}
}

function held<T>() {
    let release: (value: T) => void = () => {}
    const promise = new Promise<T>((resolve) => {
        release = resolve
    })
    return {promise, release}
}

describe("AccountStore", () => {
    afterEach(() => useBadges.getState().serve(undefined))

    describe("the title worn", () => {
        const linked = () => fakeBackend(["google"], {linked: ["google"]})
        const og = {id: "og", name: "OG"}

        it("goes beside the account's name at once when it wears one, and when it reads its titles", async () => {
            const {store, progression} = setup(linked(), fakePlayer("ana"))
            await store.load()
            await vi.waitFor(() => expect(store.state()).toMatchObject({accountId: "account-1"}))

            progression.wearTitle.mockResolvedValue(og)
            expect(await store.wearTitle("og")).toEqual(og)
            expect(useBadges.getState().badges["account-1"]).toEqual({streak: 0, wornTitle: og})

            progression.titles.mockResolvedValue({wearable: [og], tracks: []})
            await store.titles()
            expect(useBadges.getState().badges["account-1"]).toEqual({streak: 0, wornTitle: undefined})
        })

        it("writes nothing for an account that changed meanwhile", async () => {
            const {store, progression} = setup(linked(), fakePlayer("ana"))
            await store.load()
            await vi.waitFor(() => expect(store.state()).toMatchObject({accountId: "account-1"}))
            const worn = held<typeof og>()
            progression.wearTitle.mockReturnValue(worn.promise)

            const wearing = store.wearTitle("og")
            await store.signOut()
            worn.release(og)
            await wearing

            expect(useBadges.getState().badges).toEqual({})
        })
    })

    describe("loading", () => {
        it("starts loading, then shows the offered providers in a fixed order", async () => {
            const {store} = setup(fakeBackend(["discord", "google"]))
            expect(store.state()).toEqual({kind: "loading"})

            await store.load()

            expect(store.state()).toEqual({kind: "ready", offered: ["google", "discord"], me: {linked: []}})
        })

        it("hides everything while sign-in is off", async () => {
            const {store} = setup(fakeBackend([]))

            await store.load()

            expect(store.state()).toEqual({kind: "hidden"})
        })

        it("hides everything when the options cannot be read", async () => {
            const backend = fakeBackend()
            backend.signInOptions.mockImplementation(refusing("failed"))
            const {store} = setup(backend)

            await store.load()

            expect(store.state()).toEqual({kind: "hidden"})
        })

        it("still shows a linked account when no provider is offered", async () => {
            const {store} = setup(fakeBackend([], {linked: ["google"]}))

            await store.load()

            expect(store.state()).toEqual({kind: "ready", offered: [], me: {linked: ["google"]}, accountId: "account-1"})
        })

        it("shows a guest when the account cannot be read", async () => {
            const backend = fakeBackend()
            backend.me.mockImplementation(refusing("failed"))
            const {store} = setup(backend)

            await store.load()

            expect(store.state()).toMatchObject({kind: "ready", me: {linked: []}})
        })

        it("shares one read between two callers at once", async () => {
            const backend = fakeBackend()
            const {store} = setup(backend)

            await Promise.all([store.load(), store.load()])

            expect(backend.signInOptions).toHaveBeenCalledTimes(1)
            expect(backend.me).toHaveBeenCalledTimes(1)
        })

        it("tells its listeners", async () => {
            const {store} = setup(fakeBackend())
            const listener = vi.fn()
            store.subscribe(listener)

            await store.load()

            expect(listener).toHaveBeenCalled()
        })
    })

    describe("signing in", () => {
        it("remembers the provider and leaves for its page", async () => {
            const backend = fakeBackend()
            const {store, navigate, remember} = setup(backend)
            await store.load()

            await store.signIn("discord")

            expect(backend.startSignIn).toHaveBeenCalledWith("discord", "signIn")
            expect(remember).toHaveBeenCalledWith("discord", "signIn", true)
            expect(navigate).toHaveBeenCalledWith("https://discord.example/authorize")
        })

        it("links from a linked account, and remembers it is a link", async () => {
            const backend = fakeBackend(["google", "discord"], {linked: ["discord"]})
            const {store, navigate, remember} = setup(backend)
            await store.load()

            await store.link("google")

            expect(backend.startSignIn).toHaveBeenCalledWith("google", "link")
            expect(remember).toHaveBeenCalledWith("google", "link", true)
            expect(navigate).toHaveBeenCalledWith("https://google.example/authorize")
        })

        it("shows a guest when a link finds the account gone", async () => {
            const backend = fakeBackend(["google", "discord"], {linked: ["discord"]})
            backend.startSignIn.mockImplementation(refusing("notSignedIn"))
            const {store} = setup(backend)
            await store.load()

            await store.link("google")

            expect(store.state()).toEqual({
                kind: "ready", offered: ["google", "discord"], me: {linked: []}, failure: "notSignedIn",
            })
        })

        it.each<[string, Me, "signIn" | "link"]>([
            ["a guest signs in with it", {linked: []}, "signIn"],
            ["an account signed in with Google links it", {linked: ["google"]}, "link"],
            ["an account signed in with Discord links it again", {linked: ["discord"]}, "link"],
        ])("connects Discord, which joins the server: %s", async (_, me, intent) => {
            const backend = fakeBackend(["google", "discord"], me)
            const {store, navigate, remember} = setup(backend)
            await store.load()

            await store.connectDiscord()

            expect(backend.startSignIn).toHaveBeenCalledWith("discord", intent)
            expect(remember).toHaveBeenCalledWith("discord", intent, true)
            expect(navigate).toHaveBeenCalledWith("https://discord.example/authorize")
        })

        it.each<[string, (store: AccountStore) => Promise<void>]>([
            ["a connection", (store) => store.connectDiscord()],
            ["a sign-in", (store) => store.signIn("discord")],
            ["a link", (store) => store.link("discord")],
        ])("pledges the page's flag before Discord's %s, whose join gives the flag's role", async (_, leave) => {
            const backend = fakeBackend()
            const {store, claimFlag} = setup(backend)
            await store.load()
            const calls: string[] = []
            claimFlag.mockImplementation(async () => {
                calls.push("pledge")
            })
            backend.startSignIn.mockImplementation(async () => {
                calls.push("leave")
                return "https://discord.example/authorize"
            })

            await leave(store)

            expect(calls).toEqual(["pledge", "leave"])
        })

        it("leaves for Discord all the same when the pledge before it fails", async () => {
            const backend = fakeBackend()
            const {store, claimFlag, navigate} = setup(backend)
            await store.load()
            claimFlag.mockRejectedValue(new Error("planet unreachable"))
            vi.spyOn(console, "error").mockImplementation(() => {})

            await store.connectDiscord()

            expect(navigate).toHaveBeenCalledWith("https://discord.example/authorize")
        })

        it("pledges nothing before another provider's sign-in", async () => {
            const backend = fakeBackend()
            const {store, claimFlag} = setup(backend)
            await store.load()

            await store.signIn("google")

            expect(claimFlag).not.toHaveBeenCalled()
        })

        it("throws a refused Discord connection, for the button that asked, and keeps the panel as it was", async () => {
            const backend = fakeBackend()
            backend.startSignIn.mockImplementation(refusing("tooManyTries"))
            const {store} = setup(backend)
            await store.load()

            await expect(store.connectDiscord()).rejects.toMatchObject({failure: "tooManyTries"})

            expect(store.state()).toEqual({kind: "ready", offered: ["google", "discord"], me: {linked: []}})
        })

        it("leaves from the callback page without a load, and throws there", async () => {
            const backend = fakeBackend()
            const {store, navigate} = setup(backend)

            await store.leaveFor("google", "link")
            expect(backend.startSignIn).toHaveBeenCalledWith("google", "link")
            expect(navigate).toHaveBeenCalledWith("https://google.example/authorize")

            backend.startSignIn.mockImplementation(refusing("tooManyTries"))
            await expect(store.leaveFor("google", "signIn")).rejects.toMatchObject({failure: "tooManyTries"})
        })

        it("is busy while the server answers, and starts nothing else meanwhile", async () => {
            const backend = fakeBackend()
            let release = () => {}
            backend.startSignIn.mockImplementation(() => new Promise<string>((resolve) => {
                release = () => resolve("https://google.example")
            }))
            const {store} = setup(backend)
            await store.load()

            const signingIn = store.signIn("google")
            expect(store.state()).toMatchObject({busy: "signIn"})

            await store.signOut()
            expect(backend.signOut).not.toHaveBeenCalled()

            release()
            await signingIn
        })

        it("does nothing before the load", async () => {
            const backend = fakeBackend()
            const {store} = setup(backend)

            await store.signIn("google")

            expect(backend.startSignIn).not.toHaveBeenCalled()
        })

        it("reports a spent budget and stays where it was", async () => {
            const backend = fakeBackend()
            backend.startSignIn.mockImplementation(refusing("tooManyTries"))
            const {store, navigate} = setup(backend)
            await store.load()

            await store.signIn("google")

            expect(navigate).not.toHaveBeenCalled()
            expect(store.state()).toEqual({
                kind: "ready", offered: ["google", "discord"], me: {linked: []}, failure: "tooManyTries",
            })
        })

        it("takes away a button the server says it does not offer", async () => {
            const backend = fakeBackend()
            backend.startSignIn.mockImplementation(refusing("notOffered"))
            const {store} = setup(backend)
            await store.load()

            await store.signIn("google")

            expect(store.state()).toMatchObject({offered: ["discord"], failure: "notOffered"})
        })

        it("hides the section when the server turned sign-in off since the load", async () => {
            const backend = fakeBackend()
            backend.startSignIn.mockImplementation(refusing("off"))
            const {store} = setup(backend)
            await store.load()

            await store.signIn("google")

            expect(store.state()).toEqual({kind: "hidden"})
        })

        it("clears the last failure when the next action starts", async () => {
            const backend = fakeBackend()
            backend.startSignIn.mockImplementationOnce(refusing("tooManyTries"))
            const {store} = setup(backend)
            await store.load()
            await store.signIn("google")

            await store.signIn("google")

            expect(store.state()).not.toHaveProperty("failure")
        })
    })

    describe("completing a sign-in", () => {
        it("invalidates the click token, then reads the account again", async () => {
            const backend = fakeBackend()
            const {store, session} = setup(backend)
            backend.me.mockImplementation(async () => ({linked: ["google"]}))

            await store.completeSignIn("code", "state")

            expect(backend.completeSignIn).toHaveBeenCalledWith("code", "state")
            expect(session.invalidate).toHaveBeenCalledTimes(1)
            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["google"]}})
        })

        it("marks the guest it gave a first identity, which earns a refill", async () => {
            const backend = fakeBackend()
            backend.completeSignIn.mockResolvedValue("linked")
            backend.me.mockImplementation(async () => ({linked: ["google"]}))
            const {store} = setup(backend)

            await store.completeSignIn("code", "state")

            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["google"]}, guestLinked: true})
        })

        it("marks no other sign-in: a second provider, an account that was, a new one", async () => {
            const cases = [["linked", ["google", "discord"]], ["signedIn", ["google"]], ["created", ["google"]]] as const
            for (const [outcome, linked] of cases) {
                const backend = fakeBackend()
                backend.completeSignIn.mockResolvedValue(outcome)
                backend.me.mockImplementation(async () => ({linked: [...linked]}))
                const {store} = setup(backend)

                await store.completeSignIn("code", "state")

                expect(store.state(), outcome).not.toHaveProperty("guestLinked")
            }
        })

        it("marks an account it brought back, until the player is told", async () => {
            const backend = fakeBackend()
            backend.completeSignIn.mockResolvedValue("restored")
            backend.me.mockImplementation(async () => ({linked: ["google"]}))
            const {store} = setup(backend)

            await store.completeSignIn("code", "state")
            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["google"]}, restored: true})
            expect(store.state()).not.toHaveProperty("guestLinked")

            store.welcomedBack()
            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["google"]}})
            expect(store.state()).not.toHaveProperty("restored", true)
        })

        it("marks a Discord sign-in, which joins the server a moment after it comes back", async () => {
            const backend = fakeBackend()
            backend.completeSignIn.mockResolvedValue("signedIn")
            backend.me.mockImplementation(async () => ({linked: ["discord"]}))
            const {store} = setup(backend)

            await store.completeSignIn("code", "state", {provider: "discord", intent: "signIn", emails: true})

            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["discord"]}, joiningDiscord: true})
        })

        it("marks no other provider's sign-in, nor one whose provider was forgotten, as Discord's", async () => {
            for (const provider of ["google", undefined] as const) {
                const backend = fakeBackend()
                backend.me.mockImplementation(async () => ({linked: ["google"]}))
                const {store} = setup(backend)

                await store.completeSignIn("code", "state", provider && {provider, intent: "signIn", emails: true})

                expect(store.state(), provider).not.toHaveProperty("joiningDiscord")
            }
        })

        it("marks no other sign-in as one that brought an account back", async () => {
            for (const outcome of ["linked", "signedIn", "created"] as const) {
                const backend = fakeBackend()
                backend.completeSignIn.mockResolvedValue(outcome)
                backend.me.mockImplementation(async () => ({linked: ["google"]}))
                const {store} = setup(backend)

                await store.completeSignIn("code", "state")

                expect(store.state(), outcome).not.toHaveProperty("restored", true)
            }
        })

        it("throws a refusal for the callback page and keeps the token", async () => {
            const backend = fakeBackend()
            backend.completeSignIn.mockImplementation(refusing("startAgain"))
            const {store, session} = setup(backend)

            await expect(store.completeSignIn("code", "state")).rejects.toMatchObject({failure: "startAgain"})
            expect(session.invalidate).not.toHaveBeenCalled()
        })
    })

    describe("leaving the account", () => {
        const actions = ["signOut", "signOutEverywhere", "deleteAccount"] as const

        for (const action of actions) {
            it(`${action} leaves a guest and invalidates the click token`, async () => {
                const backend = fakeBackend(["google", "discord"], {linked: ["google"]})
                const {store, session} = setup(backend)
                await store.load()

                await store[action]()

                expect(backend[action]).toHaveBeenCalledTimes(1)
                expect(session.invalidate).toHaveBeenCalledTimes(1)
                expect(store.state()).toEqual({kind: "ready", offered: ["google", "discord"], me: {linked: []}})
            })

            it(`${action} forgets the username`, async () => {
                const {store} = setup(fakeBackend(["google"], {linked: ["google"]}), fakePlayer("ana"))
                await store.load()
                await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))

                await store[action]()

                expect(store.state()).not.toHaveProperty("username", "ana")
            })
        }

        it("treats an account already gone as done", async () => {
            const backend = fakeBackend(["google"], {linked: ["google"]})
            backend.deleteAccount.mockImplementation(refusing("notSignedIn"))
            const {store, session} = setup(backend)
            await store.load()

            await store.deleteAccount()

            expect(session.invalidate).toHaveBeenCalledTimes(1)
            expect(store.state()).toEqual({kind: "ready", offered: ["google"], me: {linked: []}})
        })

        it("keeps the account and the token when the server fails", async () => {
            const backend = fakeBackend(["google"], {linked: ["google"]})
            backend.deleteAccount.mockImplementation(refusing("failed"))
            const {store, session} = setup(backend)
            await store.load()

            await store.deleteAccount()

            expect(session.invalidate).not.toHaveBeenCalled()
            expect(store.state()).toEqual({kind: "ready", offered: ["google"], me: {linked: ["google"]}, accountId: "account-1", failure: "failed"})
        })

        it("hides the section after signing out when sign-in is off", async () => {
            const {store} = setup(fakeBackend([], {linked: ["discord"]}))
            await store.load()

            await store.signOut()

            expect(store.state()).toEqual({kind: "hidden"})
        })
    })
    describe("the username", () => {
        const linked = () => fakeBackend(["google"], {linked: ["google"]})

        it("is read once the account shows a linked provider", async () => {
            const {store, player} = setup(linked(), fakePlayer("ana"))

            await store.load()

            await vi.waitFor(() => expect(store.state()).toEqual({
                kind: "ready", offered: ["google"], me: {linked: ["google"]}, accountId: "account-1", username: "ana", color: NameColor.UNSPECIFIED,
            }))
            expect(player.profile).toHaveBeenCalledTimes(1)
        })

        it("is not read for a guest", async () => {
            const {store, player} = setup(fakeBackend(), fakePlayer("ana"))

            await store.load()

            expect(player.profile).not.toHaveBeenCalled()
            expect(store.state()).not.toHaveProperty("username", "ana")
        })

        it("shows the section before the read answers", async () => {
            const player = fakePlayer()
            const profile = held<Profile>()
            player.profile.mockReturnValue(profile.promise)
            const {store} = setup(linked(), player)

            await store.load()
            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["google"]}})

            profile.release({accountId: "account-1", name: "ana"})
            await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))
        })

        it("is left unknown when the read fails, and the section still shows", async () => {
            const player = fakePlayer()
            player.profile.mockImplementation(refusingName("failed"))
            const {store} = setup(linked(), player)

            await store.load()
            await vi.waitFor(() => expect(player.profile).toHaveBeenCalled())

            expect(store.state()).toEqual({kind: "ready", offered: ["google"], me: {linked: ["google"]}})
        })

        it("comes with when it may change again", async () => {
            const player = fakePlayer("ana")
            player.profile.mockResolvedValue({accountId: "account-1", name: "ana", color: NameColor.UNSPECIFIED, renamableAt: 1_700_000_000_000})
            const {store} = setup(linked(), player)

            await store.load()

            await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana", renamableAt: 1_700_000_000_000}))
        })

        it("is none while the player has not chosen one", async () => {
            const {store, player} = setup(linked(), fakePlayer(""))

            await store.load()
            await vi.waitFor(() => expect(player.profile).toHaveBeenCalled())

            expect(store.state()).toEqual({kind: "ready", offered: ["google"], me: {linked: ["google"]}, accountId: "account-1"})
        })

        it("drops a read that lands after the player signed out", async () => {
            const player = fakePlayer()
            const profile = held<Profile>()
            player.profile.mockReturnValue(profile.promise)
            const {store} = setup(linked(), player)
            await store.load()

            await store.signOut()
            profile.release({accountId: "account-1", name: "ana"})
            await profile.promise

            expect(store.state()).toEqual({kind: "ready", offered: ["google"], me: {linked: []}})
        })

        it("is read again after a sign-in completes", async () => {
            const backend = fakeBackend()
            backend.me.mockImplementation(async () => ({linked: ["google"]}))
            const {store, player} = setup(backend, fakePlayer("ana"))

            await store.completeSignIn("code", "state")

            await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))
            expect(player.profile).toHaveBeenCalledTimes(1)
        })

        it("is kept when another action fails", async () => {
            const backend = linked()
            backend.signOut.mockImplementation(refusing("failed"))
            const {store} = setup(backend, fakePlayer("ana"))
            await store.load()
            await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))

            await store.signOut()

            expect(store.state()).toMatchObject({username: "ana", failure: "failed"})
        })

        describe("saving it", () => {
            it("is busy while the server answers, then shows the name it stored", async () => {
                const player = fakePlayer()
                const saved = held<Profile>()
                player.setName.mockReturnValue(saved.promise)
                const {store} = setup(linked(), player)
                await store.load()

                const saving = store.setUsername("Ana")
                expect(player.setName).toHaveBeenCalledWith("Ana")
                expect(store.state()).toMatchObject({naming: true})

                saved.release({accountId: "account-1", name: "Ana"})
                await saving

                expect(store.state()).toEqual({
                    kind: "ready", offered: ["google"], me: {linked: ["google"]}, accountId: "account-1", username: "Ana",
                })
            })

            it("reports why it was refused and keeps the name it had", async () => {
                const player = fakePlayer("ana")
                player.setName.mockImplementation(refusingName("taken"))
                const {store} = setup(linked(), player)
                await store.load()
                await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))

                await store.setUsername("bo")

                expect(store.state()).toEqual({
                    kind: "ready", offered: ["google"], me: {linked: ["google"]}, accountId: "account-1", username: "ana", color: NameColor.UNSPECIFIED,
                    nameFailure: "taken",
                })
            })

            it("keeps when the name it stored may change again", async () => {
                const player = fakePlayer()
                player.setName.mockResolvedValue({accountId: "account-1", name: "Ana", renamableAt: 1_700_000_000_000})
                const {store} = setup(linked(), player)
                await store.load()

                await store.setUsername("Ana")

                expect(store.state()).toMatchObject({username: "Ana", renamableAt: 1_700_000_000_000})
            })

            it("keeps when a change refused as too soon is allowed", async () => {
                const player = fakePlayer("ana")
                player.setName.mockRejectedValue(new RenameTooSoonError(1_700_000_000_000))
                const {store} = setup(linked(), player)
                await store.load()
                await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))

                await store.setUsername("bo")

                expect(store.state()).toMatchObject({username: "ana", nameFailure: "tooSoon", renamableAt: 1_700_000_000_000})
            })

            it("clears the last refusal when the next save starts", async () => {
                const player = fakePlayer()
                player.setName.mockImplementationOnce(refusingName("invalid"))
                const {store} = setup(linked(), player)
                await store.load()
                await store.setUsername("bo")

                const saving = store.setUsername("bob")
                expect(store.state()).not.toHaveProperty("nameFailure")
                await saving
            })

            it("does nothing for a guest", async () => {
                const {store, player} = setup(fakeBackend())
                await store.load()

                await store.setUsername("ana")

                expect(player.setName).not.toHaveBeenCalled()
            })

            it("does nothing before the load", async () => {
                const {store, player} = setup(linked())

                await store.setUsername("ana")

                expect(player.setName).not.toHaveBeenCalled()
            })

            it("does not start while another action runs", async () => {
                const backend = linked()
                const signingOut = held<undefined>()
                backend.signOut.mockReturnValue(signingOut.promise)
                const {store, player} = setup(backend)
                await store.load()

                const out = store.signOut()
                await store.setUsername("ana")

                expect(player.setName).not.toHaveBeenCalled()
                signingOut.release(undefined)
                await out
            })

            it("holds every other action back while it runs", async () => {
                const backend = linked()
                const player = fakePlayer()
                const saved = held<Profile>()
                player.setName.mockReturnValue(saved.promise)
                const {store} = setup(backend, player)
                await store.load()

                const saving = store.setUsername("ana")
                await store.signOut()

                expect(backend.signOut).not.toHaveBeenCalled()
                saved.release({accountId: "account-1", name: "ana"})
                await saving
            })

            it("drops an answer that lands after the account was read again", async () => {
                const backend = linked()
                const player = fakePlayer()
                const saved = held<Profile>()
                player.setName.mockReturnValue(saved.promise)
                const {store} = setup(backend, player)
                await store.load()

                const saving = store.setUsername("ana")
                backend.me.mockImplementation(async () => ({linked: []}))
                await store.completeSignIn("code", "state")
                saved.release({accountId: "account-1", name: "ana"})
                await saving

                expect(store.state()).toEqual({kind: "ready", offered: ["google"], me: {linked: []}})
            })
        })
    })

    describe("the page's language", () => {
        const linked = () => fakeBackend(["google"], {linked: ["google"]})
        const keeping = (language: ChosenLanguage) => {
            const player = fakePlayer("ana")
            player.profile.mockResolvedValue({accountId: "account-1", name: "ana", color: NameColor.UNSPECIFIED, language})
            return player
        }

        it("is told to a signed-in account that keeps none, with no username too", async () => {
            const {store, player} = setup(linked(), fakePlayer(""), fakeProgression(), {language: "fr", picked: true})

            await store.load()

            await vi.waitFor(() => expect(player.setLanguage).toHaveBeenCalledWith({language: "fr", picked: true}))
            expect(player.setLanguage).toHaveBeenCalledTimes(1)
        })

        it("is told when it differs from the one the account keeps", async () => {
            const player = keeping({language: "en", picked: false})
            const {store} = setup(linked(), player, fakeProgression(), {language: "de", picked: false})

            await store.load()

            await vi.waitFor(() => expect(player.setLanguage).toHaveBeenCalledWith({language: "de", picked: false}))
        })

        it("is not told when the account keeps it, nor the browser's over the player's pick", async () => {
            for (const [page, kept] of [
                [{language: "fr", picked: true}, {language: "fr", picked: true}],
                [{language: "en", picked: false}, {language: "fr", picked: true}],
            ] satisfies [ChosenLanguage, ChosenLanguage][]) {
                const player = keeping(kept)
                const {store} = setup(linked(), player, fakeProgression(), page)

                await store.load()
                await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))

                expect(player.setLanguage).not.toHaveBeenCalled()
            }
        })

        it("is not told for a guest", async () => {
            const {store, player} = setup(fakeBackend(), fakePlayer(), fakeProgression(), {language: "fr", picked: true})

            await store.load()

            expect(player.setLanguage).not.toHaveBeenCalled()
        })

        it("changes nothing on the page when the server refuses it: the next load tells it again", async () => {
            const error = vi.spyOn(console, "error").mockImplementation(() => {})
            const player = fakePlayer("ana")
            player.setLanguage.mockImplementation(refusingName("failed"))
            const {store} = setup(linked(), player, fakeProgression(), {language: "fr", picked: true})

            await store.load()

            await vi.waitFor(() => expect(error).toHaveBeenCalled())
            expect(store.state()).toMatchObject({username: "ana"})
            error.mockRestore()
        })
    })

    describe("the color", () => {
        const linked = () => fakeBackend(["google"], {linked: ["google"]})

        it("is read with the username", async () => {
            const {store} = setup(linked(), fakePlayer("ana", NameColor.TEAL))

            await store.load()

            await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana", color: NameColor.TEAL}))
        })

        it("shows the pick while the server answers, then the color it stored", async () => {
            const player = fakePlayer("ana")
            const saved = held<NameColor>()
            player.setColor.mockReturnValue(saved.promise)
            const {store} = setup(linked(), player)
            await store.load()
            await vi.waitFor(() => expect(store.state()).toMatchObject({username: "ana"}))

            const saving = store.setColor(NameColor.PINK)
            expect(player.setColor).toHaveBeenCalledWith(NameColor.PINK)
            expect(store.state()).toMatchObject({color: NameColor.PINK, coloring: true})

            saved.release(NameColor.PINK)
            await saving

            expect(store.state()).toEqual({
                kind: "ready", offered: ["google"], me: {linked: ["google"]}, accountId: "account-1", username: "ana", color: NameColor.PINK,
            })
        })

        it("reports why it was refused and keeps the color it had", async () => {
            const player = fakePlayer("ana", NameColor.TEAL)
            player.setColor.mockImplementation(refusingName("unnamed"))
            const {store} = setup(linked(), player)
            await store.load()
            await vi.waitFor(() => expect(store.state()).toMatchObject({color: NameColor.TEAL}))

            await store.setColor(NameColor.PINK)

            expect(store.state()).toMatchObject({color: NameColor.TEAL, colorFailure: "unnamed"})
        })

        it("is not asked for before a username is known", async () => {
            const {store, player} = setup(linked(), fakePlayer(""))
            await store.load()

            await store.setColor(NameColor.PINK)

            expect(player.setColor).not.toHaveBeenCalled()
        })

        it("is kept through a rename", async () => {
            const {store} = setup(linked(), fakePlayer("ana", NameColor.TEAL))
            await store.load()
            await vi.waitFor(() => expect(store.state()).toMatchObject({color: NameColor.TEAL}))

            await store.setUsername("bo")

            expect(store.state()).toMatchObject({username: "bo", color: NameColor.TEAL})
        })

        it("is forgotten with the account", async () => {
            const {store} = setup(linked(), fakePlayer("ana", NameColor.TEAL))
            await store.load()
            await vi.waitFor(() => expect(store.state()).toMatchObject({color: NameColor.TEAL}))

            await store.signOut()

            expect(store.state()).not.toHaveProperty("color", NameColor.TEAL)
        })
    })

    describe("the marketing box at sign-in", () => {
        it.each([[false], [true]])("goes with the provider the browser leaves for, ticked or not: %s", async (ticked) => {
            const {store, remember} = setup(fakeBackend())
            await store.load()

            await store.signIn("google", ticked)

            expect(remember).toHaveBeenCalledWith("google", "signIn", ticked)
        })

        it.each<[string, (store: AccountStore) => Promise<void>]>([
            ["a link", (store) => store.link("discord")],
            ["Discord's join", (store) => store.connectDiscord()],
        ])("shows nowhere %s goes from, so it says nothing", async (_, leave) => {
            const {store, remember} = setup(fakeBackend(["google", "discord"], {linked: ["google"]}))
            await store.load()

            await leave(store)

            expect(remember).toHaveBeenCalledWith("discord", "link", true)
        })

        it("unticked, says no once the provider's sign-in lands, and once", async () => {
            const backend = fakeBackend()
            backend.me.mockImplementation(async () => ({linked: ["google"]}))
            const {store, optOutOfEmails} = setup(backend)

            await store.completeSignIn("code", "state", {provider: "google", intent: "signIn", emails: false})

            expect(optOutOfEmails).toHaveBeenCalledTimes(1)
            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["google"]}})
        })

        it("ticked, or forgotten by the tab, writes nothing: a player who once said no stays at no", async () => {
            for (const remembered of [{provider: "google", intent: "signIn", emails: true} as const, undefined]) {
                const backend = fakeBackend()
                backend.me.mockImplementation(async () => ({linked: ["google"]}))
                const {store, optOutOfEmails} = setup(backend)

                await store.completeSignIn("code", "state", remembered)

                expect(optOutOfEmails).not.toHaveBeenCalled()
            }
        })

        it("says nothing when the sign-in leaves the page on no account", async () => {
            const {store, optOutOfEmails} = setup(fakeBackend())

            await store.completeSignIn("code", "state", {provider: "google", intent: "signIn", emails: false})

            expect(optOutOfEmails).not.toHaveBeenCalled()
        })

        it("unticked, says no once the emailed code signs in, and not for a wrong code", async () => {
            const backend = fakeBackend(["google", "email"])
            const {store, optOutOfEmails} = setup(backend)
            await store.load()
            await store.sendCode("player@example.com", "signIn")

            backend.completeEmailSignIn.mockImplementationOnce(refusing("wrongCode"))
            await store.checkCode("999999", false)
            expect(optOutOfEmails).not.toHaveBeenCalled()

            backend.me.mockImplementation(async () => ({linked: ["email"]}))
            await store.checkCode("123456", false)
            expect(optOutOfEmails).toHaveBeenCalledTimes(1)
        })

        it("ticked, the emailed code writes nothing", async () => {
            const backend = fakeBackend(["google", "email"])
            const {store, optOutOfEmails} = setup(backend)
            await store.load()
            await store.sendCode("player@example.com", "signIn")
            backend.me.mockImplementation(async () => ({linked: ["email"]}))

            await store.checkCode("123456")

            expect(optOutOfEmails).not.toHaveBeenCalled()
        })

        it("lands the sign-in whatever the no answers, and logs a no that failed", async () => {
            const error = vi.spyOn(console, "error").mockImplementation(() => {})
            const backend = fakeBackend()
            backend.me.mockImplementation(async () => ({linked: ["google"]}))
            const {store, optOutOfEmails} = setup(backend)
            optOutOfEmails.mockRejectedValue(new Error("down"))

            await store.completeSignIn("code", "state", {provider: "google", intent: "signIn", emails: false})

            expect(store.state()).toMatchObject({kind: "ready", me: {linked: ["google"]}})
            await vi.waitFor(() => expect(error).toHaveBeenCalled())
        })
    })

    describe("signing in by email", () => {
        const withEmail = (me: Me = {linked: []}) => fakeBackend(["google", "email"], me)

        it("sends a code, then asks for it", async () => {
            const backend = withEmail()
            const {store} = setup(backend)
            await store.load()

            await store.sendCode("player@example.com", "signIn")

            expect(backend.startEmailSignIn).toHaveBeenCalledWith("player@example.com", "signIn")
            expect(store.state()).toEqual({
                kind: "ready", offered: ["google", "email"], me: {linked: []},
                code: {address: "player@example.com", intent: "signIn"},
            })
        })

        it("keeps the address step and says why when no code was sent", async () => {
            const backend = withEmail()
            backend.startEmailSignIn.mockImplementation(refusing("disposableEmail"))
            const {store} = setup(backend)
            await store.load()

            await store.sendCode("player@mailinator.com", "signIn")

            expect(store.state()).toEqual({kind: "ready", offered: ["google", "email"], me: {linked: []}, failure: "disposableEmail"})
        })

        it("keeps the code step while the code is checked", async () => {
            const backend = withEmail()
            const checked = held<void>()
            backend.completeEmailSignIn.mockReturnValue(checked.promise)
            const {store} = setup(backend)
            await store.load()
            await store.sendCode("player@example.com", "signIn")

            const checking = store.checkCode("123456")

            expect(store.state()).toMatchObject({busy: "checkCode", code: {address: "player@example.com"}})
            checked.release()
            await checking
        })

        it("signs in with the right code, then reads the account again", async () => {
            const backend = withEmail()
            const {store, session} = setup(backend)
            await store.load()
            await store.sendCode("player@example.com", "signIn")
            backend.me.mockImplementation(async () => ({linked: ["email"]}))

            await store.checkCode("123456")

            expect(backend.completeEmailSignIn).toHaveBeenCalledWith("123456")
            expect(session.invalidate).toHaveBeenCalled()
            expect(store.state()).toEqual({kind: "ready", offered: ["google", "email"], me: {linked: ["email"]}, accountId: "account-1"})
        })

        it("marks the guest a right code gave a first identity", async () => {
            const backend = withEmail()
            backend.completeEmailSignIn.mockResolvedValue("linked")
            const {store} = setup(backend)
            await store.load()
            await store.sendCode("player@example.com", "signIn")
            backend.me.mockImplementation(async () => ({linked: ["email"]}))

            await store.checkCode("123456")

            expect(store.state()).toMatchObject({me: {linked: ["email"]}, guestLinked: true})
        })

        it("keeps the code step for a wrong code", async () => {
            const backend = withEmail()
            backend.completeEmailSignIn.mockImplementation(refusing("wrongCode"))
            const {store, session} = setup(backend)
            await store.load()
            await store.sendCode("player@example.com", "signIn")

            await store.checkCode("999999")

            expect(store.state()).toMatchObject({failure: "wrongCode", code: {address: "player@example.com"}})
            expect(session.invalidate).not.toHaveBeenCalled()
        })

        it("goes back to the address when the code is spent", async () => {
            const backend = withEmail()
            backend.completeEmailSignIn.mockImplementation(refusing("newCode"))
            const {store} = setup(backend)
            await store.load()
            await store.sendCode("player@example.com", "signIn")

            await store.checkCode("123456")

            expect(store.state()).toEqual({kind: "ready", offered: ["google", "email"], me: {linked: []}, failure: "newCode"})
        })

        it("goes back to the address on request", async () => {
            const {store} = setup(withEmail())
            await store.load()
            await store.sendCode("player@example.com", "signIn")

            store.cancelCode()

            expect(store.state()).toEqual({kind: "ready", offered: ["google", "email"], me: {linked: []}})
        })

        it("checks nothing without a code on its way", async () => {
            const backend = withEmail()
            const {store} = setup(backend)
            await store.load()

            await store.checkCode("123456")

            expect(backend.completeEmailSignIn).not.toHaveBeenCalled()
        })

        it("takes the email form away when the server no longer offers it", async () => {
            const backend = withEmail()
            backend.startEmailSignIn.mockImplementation(refusing("notOffered"))
            const {store} = setup(backend)
            await store.load()

            await store.sendCode("player@example.com", "signIn")

            expect(store.state()).toMatchObject({offered: ["google"], failure: "notOffered"})
        })
    })
})
