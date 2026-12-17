import {ReactNode} from "react"
import Art from "../art/Art.tsx"
import {useScreen} from "./screenStore.ts"
import {useChat} from "../chat/chatStore.ts"
import {VideoDot} from "../video/VideoTile.tsx"
import {t} from "../../i18n/page.ts"
import "./TabBar.css"

export type Tab = "board" | "missions" | "clashes" | "chat" | "you" | "share" | "settings"

const UNREAD_CAP = 99
const ICON = 36

export type TabBarProps = {
    you?: "guest" | "player"
    missions?: number
    videoDot?: boolean
    clashes?: boolean
    lobbyChatHint?: ReactNode
}

// A tab is its symbol alone: the owner wants no words in the dock. The place's name is for a screen reader and a mouse.
export default function TabBar({you, missions, videoDot, clashes, lobbyChatHint}: TabBarProps) {
    const unread = useChat((state) => state.unread)
    const open = useScreen((screen) => screen.sheet)
    const toggleSheet = useScreen((screen) => screen.toggleSheet)

    const shown = open === "share" ? "settings" : open
    const tab = (id: Tab, label: string, icon: ReactNode, extra?: ReactNode, name?: string) =>
        <button type="button"
                className={shown === id ? "tab-bar-tab tab-bar-tab--open" : "tab-bar-tab"}
                aria-expanded={shown === id}
                aria-label={name ?? label}
                title={label}
                onClick={() => toggleSheet(id)}>
            <span className="tab-bar-plate">
                {icon}
                {extra}
            </span>
        </button>

    return <nav className="tab-bar panel" aria-label={t("hud.game")}>
        {tab("board", t("menu.board"), <Art name="trophy" size={ICON}/>)}
        {missions !== undefined && tab("missions", t("menu.missions"), <Art name="target" size={ICON}/>,
            missions > 0 && <span className="chip tab-bar-badge" key={missions} aria-hidden="true">{missions}</span>,
            missions === 0 ? undefined : t("menu.missionsNews", {count: missions}))}
        {clashes && tab("clashes", t("clashes.name"), <Art name="swords" size={ICON}/>)}
        <div className="tab-bar-chat">
            {tab("chat", t("menu.chat"), <Art name="chat" size={ICON}/>,
                unread > 0 && <span className="chip tab-bar-badge chip-unread" key={unread} aria-hidden="true">
                    {unread > UNREAD_CAP ? t("hud.overCap", {count: UNREAD_CAP}) : unread}
                </span>,
                unread === 0 ? undefined : t("menu.chatNews", {count: unread}))}
            {shown !== "chat" && lobbyChatHint}
        </div>
        {you && tab("you", you === "guest" ? t("common.signIn") : t("menu.you"), <Art name="person" size={ICON}/>,
            you === "guest" && <span className="tab-bar-dot" aria-hidden="true"/>)}
        {tab("settings", t("menu.settings"), <Art name="gear" size={ICON}/>, videoDot && <VideoDot/>)}
    </nav>
}
