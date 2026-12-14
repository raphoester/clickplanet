import {ReactNode, RefObject, useLayoutEffect, useRef, useState} from "react"
import {ChatIcon, SettingsIcon, ShareIcon, TargetIcon, TrophyIcon, UserIcon} from "@clickplanet/ui/icons.tsx"
import {useScreen} from "./screenStore.ts"
import {useChat} from "../chat/chatStore.ts"
import {VideoDot} from "../video/VideoTile.tsx"
import {t} from "../../i18n/page.ts"
import "./TabBar.css"

export type Tab = "board" | "missions" | "chat" | "you" | "share" | "settings"

const UNREAD_CAP = 99
const ICON = 26

export type TabBarProps = {
    you?: "guest" | "player"
    missions?: number
    // The video of the flag's day is worth making.
    videoDot?: boolean
}

export default function TabBar({you, missions, videoDot}: TabBarProps) {
    const unread = useChat((state) => state.unread)
    const open = useScreen((screen) => screen.sheet)
    const toggleSheet = useScreen((screen) => screen.toggleSheet)
    const bar = useRef<HTMLElement>(null)
    const labelled = useLabelsFit(bar)

    const tab = (id: Tab, label: string, icon: ReactNode, extra?: ReactNode, name?: string) =>
        <button type="button"
                className={open === id ? "tab-bar-tab tab-bar-tab--open" : "tab-bar-tab"}
                aria-expanded={open === id}
                aria-label={name ?? label}
                title={label}
                onClick={() => toggleSheet(id)}>
            {icon}
            <span className="tab-bar-label" aria-hidden="true">{label}</span>
            {extra}
        </button>

    // Each tab shows its place's name under its icon, and is as wide as that word. A word is never cut nor wrapped:
    // where the six words do not fit the bar, the tabs show their icons alone, each as wide as the others.
    return <nav ref={bar}
                className={labelled ? "tab-bar panel" : "tab-bar tab-bar--icons panel"}
                aria-label={t("hud.game")}>
        {tab("board", t("menu.board"), <TrophyIcon size={ICON}/>)}
        {missions !== undefined && tab("missions", t("menu.missions"), <TargetIcon size={ICON}/>,
            missions > 0 && <span className="chip tab-bar-badge" key={missions} aria-hidden="true">{missions}</span>,
            missions === 0 ? undefined : t("menu.missionsNews", {count: missions}))}
        {tab("chat", t("menu.chat"), <ChatIcon size={ICON}/>,
            unread > 0 && <span className="chip tab-bar-badge" key={unread} aria-hidden="true">
                {unread > UNREAD_CAP ? t("hud.overCap", {count: UNREAD_CAP}) : unread}
            </span>,
            unread === 0 ? undefined : t("menu.chatNews", {count: unread}))}
        {you && tab("you", you === "guest" ? t("common.signIn") : t("menu.you"), <UserIcon size={ICON}/>,
            you === "guest" && <span className="tab-bar-dot" aria-hidden="true"/>)}
        {tab("share", t("menu.share"), <ShareIcon size={ICON}/>, videoDot && <VideoDot/>)}
        {tab("settings", t("menu.settings"), <SettingsIcon size={ICON}/>)}
    </nav>
}

// Whether the labels fit the bar's width on one line each. Measured with the labels shown, at each resize, each change
// of the words and each font that ends loading: a face that lands late makes the words wider.
function useLabelsFit(bar: RefObject<HTMLElement | null>): boolean {
    const [fit, setFit] = useState(true)
    useLayoutEffect(() => {
        const nav = bar.current
        if (!nav || typeof ResizeObserver === "undefined") return
        const measure = () => {
            nav.classList.remove("tab-bar--icons")
            const fits = [...nav.querySelectorAll<HTMLElement>(".tab-bar-label")]
                .every((label) => label.scrollWidth <= label.clientWidth + 1)
                && nav.scrollWidth <= nav.clientWidth + 1
            nav.classList.toggle("tab-bar--icons", !fits)
            setFit(fits)
        }
        measure()
        const observer = new ResizeObserver(measure)
        observer.observe(nav)
        const words = new MutationObserver(measure)
        words.observe(nav, {subtree: true, characterData: true, childList: true})
        document.fonts?.addEventListener("loadingdone", measure)
        return () => {
            observer.disconnect()
            words.disconnect()
            document.fonts?.removeEventListener("loadingdone", measure)
        }
    }, [bar])
    return fit
}
