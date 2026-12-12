import {ReactElement} from "react"
import {CLIENTS} from "../clients.ts"
import {ClipStatsPage} from "../clips/ClipStatsPage.tsx"
import {LabPage} from "../lab/LabPage.tsx"
import {ClipsPage} from "../navigation.ts"
import {VideosPage} from "../videos/VideosPage.tsx"

export default function Clips({page}: {page: ClipsPage}): ReactElement {
    const {alerts, auth, clips, publishing} = CLIENTS

    switch (page) {
    case "clips":
        return <ClipStatsPage publishing={publishing}/>
    case "lab":
        return <LabPage publishing={publishing} auth={auth} alerts={alerts}/>
    case "videos":
        return <VideosPage clips={clips}/>
    }
}
