// A completed wait must release its listener too. A map can retry many times on one long-lived signal.
export function pause(ms: number, signal?: AbortSignal): Promise<void> {
    return new Promise((resolve, reject) => {
        signal?.throwIfAborted()
        const stop = () => {
            clearTimeout(timer)
            reject(signal?.reason)
        }
        const timer = setTimeout(() => {
            signal?.removeEventListener("abort", stop)
            resolve()
        }, ms)
        signal?.addEventListener("abort", stop, {once: true})
    })
}
