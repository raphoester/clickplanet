import {NO_TIMEOUT, openStream} from "@clickplanet/net/transport.ts"
import type {SessionSource} from "./backend.ts"
import {SESSION_HEADER, type SessionProvider} from "./session.ts"

// Boxes and quizzes are offered only while their streams are open. Keep the
// page's subscriptions during a match, but never accept offers in the background.
export class WorldOffers<T> {
    private stop?: () => void
    private readonly stopFollowing: () => void
    private token?: string
    private closed = false

    constructor(
        private session: SessionProvider,
        sessions: SessionSource,
        private listen: (options: {signal: AbortSignal, headers: Headers, timeoutMs: number}) => AsyncIterable<T>,
        private take: (event: T) => void,
        private name: string,
    ) {
        this.sleepWorld(false)
        this.stopFollowing = sessions.listenForSessions(token => this.followSession(token))
    }

    private open() {
        return openStream(signal => {
            this.token = this.session.heldIdentity()
            const headers = new Headers()
            if (this.token) headers.set(SESSION_HEADER, this.token)
            return this.listen({signal, headers, timeoutMs: NO_TIMEOUT})
        }, this.take, this.name)
    }

    // The stream reads the token only on open. A late claim or an identity
    // resumed while asleep must not bring a stopped stream back to life.
    followSession(token: string | undefined) {
        if (!this.stop || !token || token === this.token) return
        this.stop()
        this.stop = this.open()
    }

    sleepWorld(asleep: boolean) {
        if (asleep) {
            this.stop?.()
            this.stop = undefined
        } else if (!this.closed && !this.stop) {
            const stop = this.open()
            this.stop = stop
            void this.session.identity().then(token => {
                if (this.stop === stop) this.followSession(token)
            })
        }
    }

    close() {
        this.closed = true
        this.sleepWorld(true)
        this.stopFollowing()
    }
}
