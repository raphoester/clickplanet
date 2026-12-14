import {useEffect, useState} from "react"

// A promise's value once it settles, for a lazily loaded backend.
export function useLoaded<T>(loading: Promise<T>): T | undefined {
    const [loaded, setLoaded] = useState<T>()
    useEffect(() => {
        let stopped = false
        loading.then((value) => {
            if (!stopped) setLoaded(() => value)
        }, (e: unknown) => console.error("could not load the clashes", e))
        return () => {
            stopped = true
        }
    }, [loading])
    return loaded
}
