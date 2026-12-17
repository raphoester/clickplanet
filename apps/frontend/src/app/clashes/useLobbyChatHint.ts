import {useCallback, useEffect, useState} from "react"

const STORAGE_KEY = "clickplanet-lobby-chat-hint"
const VISITS = 2
const DISMISSED = "dismissed"

type HintHistory = string[] | typeof DISMISSED

function readHistory(): HintHistory {
    try {
        const raw = window.localStorage.getItem(STORAGE_KEY)
        const history: unknown = raw === null ? [] : JSON.parse(raw)
        if (history === DISMISSED) return history
        if (Array.isArray(history) && history.every(id => typeof id === "string")) return history
    } catch {
        // Keep the hint usable in browsers without storage.
    }
    return []
}

function remember(history: HintHistory) {
    try {
        window.localStorage.setItem(STORAGE_KEY, JSON.stringify(history))
    } catch {
        // The current page still remembers the choice.
    }
}

export function useLobbyChatHint(lobbyId?: string) {
    const [history, setHistory] = useState(readHistory)
    const show = lobbyId !== undefined && history !== DISMISSED && (history.includes(lobbyId) || history.length < VISITS)

    useEffect(() => {
        if (!lobbyId || history === DISMISSED || history.includes(lobbyId) || history.length >= VISITS) return
        const next = [...history, lobbyId]
        remember(next)
        setHistory(next)
    }, [lobbyId, history])

    const dismiss = useCallback(() => {
        remember(DISMISSED)
        setHistory(DISMISSED)
    }, [])
    return {show, dismiss}
}
