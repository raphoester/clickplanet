import {ReactNode} from "react"
import {ChatIcon, SettingsIcon, ShareIcon, SwordsIcon, TargetIcon, TrophyIcon, UserIcon} from "@clickplanet/ui/icons.tsx"
import {useScreen} from "./screenStore.ts"
import {useChat} from "../chat/chatStore.ts"
import {VideoDot} from "../video/VideoTile.tsx"
import {t} from "../../i18n/page.ts"
import "./TabBar.css"

export type Tab = "board" | "missions" | "lobbies" | "chat" | "you" | "share" | "settings"

const UNREAD_CAP = 99
const ICON = 26

export type TabBarProps = {
    you?: "guest" | "player"
    missions?: number
    // The video of the flag's day is worth making.
    videoDot?: boolean
    // The organised battles play.
    lobbies?: boolean
}

export default function TabBar({you, missions, videoDot, lobbies}: TabBarProps) {
    const unread = useChat((state) => state.unread)
    const open = useScreen((screen) => screen.sheet)
    const toggleSheet = useScreen((screen) => screen.toggleSheet)

    const tab = (id: Tab, label: string, icon: ReactNode, extra?: ReactNode, name?: string) =>
        <button type="button"
                className={open === id ? "tab-bar-tab tab-bar-tab--open" : "tab-bar-tab"}
                aria-expanded={open === id}
                aria-label={name ?? label}
                title={label}
                onClick={() => toggleSheet(id)}>
            {icon}
            {extra}
        </button>

    // The tabs are icons alone, each as wide as the others: a label made each tab as wide as its word, and the six of
    // them uneven ("Classement" beside "Chat"). The label is the tab's name, and its tooltip in a small desktop frame.
    return <nav className="tab-bar panel" aria-label={t("hud.game")}>
        {tab("board", t("menu.board"), <TrophyIcon size={ICON}/>)}
        {missions !== undefined && tab("missions", t("menu.missions"), <TargetIcon size={ICON}/>,
            missions > 0 && <span className="chip tab-bar-badge" key={missions} aria-hidden="true">{missions}</span>,
            missions === 0 ? undefined : t("menu.missionsNews", {count: missions}))}
        {lobbies && tab("lobbies", t("lobbies.name"), <SwordsIcon size={ICON}/>)}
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
