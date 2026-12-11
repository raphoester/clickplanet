import {useEffect} from "react"
import {GuidesBackend} from "../../backends/guides.ts"
import {useGuides} from "./guidesStore.ts"

// The wait before marks made on the page are sent: a moment closed often marks twice in a row.
export const SEND_AFTER_MS = 1_000

// The page's marks go to the account, and the account's come to the page: each browser hands over what it has, then
// reads the union. Until the account is read, nothing is known and no guide shows. With no account the page's own
// marks are known, and wait for the first click's account.
export function useGuidesFeed(backend: GuidesBackend) {
    useEffect(() => {
        let live = true
        let account = false
        let queue = Promise.resolve()
        let timer: ReturnType<typeof setTimeout> | undefined

        const run = (job: () => Promise<void>) => {
            queue = queue.then(job).catch((e: unknown) => console.error("could not keep what the page showed", e))
        }
        const sync = () => run(async () => {
            const sent = useGuides.getState().unsent
            const taken = sent.length === 0 || await backend.mark(sent)
            const read = await backend.marks()
            if (!live) return
            account = read !== undefined
            useGuides.getState().learn(taken ? sent : [], read)
        })
        const send = () => run(async () => {
            const {known, unsent} = useGuides.getState()
            if (!known || !account || unsent.length === 0) return
            if (await backend.mark(unsent) && live) useGuides.getState().learn(unsent, [])
        })

        sync()
        const stopListening = backend.listenForAccount(() => (account ? send() : sync()))
        const stopWatching = useGuides.subscribe(({unsent}, before) => {
            if (unsent.length <= before.unsent.length) return
            clearTimeout(timer)
            timer = setTimeout(send, SEND_AFTER_MS)
        })
        return () => {
            live = false
            clearTimeout(timer)
            stopListening()
            stopWatching()
        }
    }, [backend])
}
