import {useMemo} from "react"
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts"
import type {ChatClashRooms} from "../../backends/chat.ts"
import type {GifSearch} from "../../backends/gifs.ts"
import type {PlayerReporter} from "../../backends/support.ts"
import {useChatRoom} from "../chat/useChatRoom.ts"

export type ClashChatRooms = {
    rooms: ChatClashRooms
    reporter: PlayerReporter
    gifs?: GifSearch
}

// The room counts while the clash's screen shows, so its button says what was missed.
export function useClashChat(chat: ClashChatRooms | undefined, clashId: string, accountId: string | undefined, seeing: boolean) {
    const backend = useMemo(() => chat?.rooms.clashRoom(clashId), [chat, clashId])
    const visible = usePageVisible()
    return useChatRoom({backend, accountId, seeing: seeing && visible})
}
