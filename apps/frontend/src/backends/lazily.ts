export function lazily<T>(start: () => Promise<T>): Promise<T> {
    let started: Promise<T> | undefined
    const run = () => started ??= start()
    return {
        then: (done, failed) => run().then(done, failed),
        catch: (failed) => run().catch(failed),
        finally: (after) => run().finally(after),
        [Symbol.toStringTag]: "Promise",
    }
}
