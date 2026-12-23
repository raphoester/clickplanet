import {ReactElement} from "react"
import {CLIENTS} from "../clients.ts"
import {CommercePage} from "../commerce/CommercePage.tsx"
import {FlagsPage} from "../flags/FlagsPage.tsx"
import {OperationsPage, Route} from "../navigation.ts"
import {AntibotRulesPanel} from "../ops/AntibotRulesPanel.tsx"
import {BonusRulesPanel} from "../ops/BonusRulesPanel.tsx"
import {CoinRulesPanel} from "../ops/CoinRulesPanel.tsx"
import {DiscordMembersPanel} from "../ops/DiscordMembersPanel.tsx"
import {MissionRulesPanel} from "../ops/MissionRulesPanel.tsx"
import {RulesPanel} from "../ops/RulesPanel.tsx"
import {SchedulePanel} from "../ops/SchedulePanel.tsx"
import {SeasonsPanel} from "../ops/SeasonsPanel.tsx"
import {TimelinePanel} from "../ops/TimelinePanel.tsx"
import {TitlesPanel} from "../ops/TitlesPanel.tsx"
import {VoidPanel} from "../ops/VoidPanel.tsx"
import {WorldVoidPanel} from "../ops/WorldVoidPanel.tsx"
import {PromoPage} from "../promo/PromoPage.tsx"

type Props = {page: OperationsPage, item: string, setRoute: (route: Route) => void}

export default function Operations({page, item, setRoute}: Props): ReactElement {
    const {alerts, antibot, bonuses, boxes, coins, flags, flagMissions, gamemaster, missions, planet, invasion, progression, promo, quizzes} = CLIENTS
    const schedule = {gamemaster, planet, antibot, bonuses, boxes, quizzes, missions}

    switch (page) {
    case "worldVoid":
        return <WorldVoidPanel invasion={invasion}/>
    case "void":
        return <VoidPanel invasion={invasion}/>
    case "commerce":
        return <CommercePage shop={CLIENTS.shop} item={item} open={month => setRoute({page, item: month})}/>
    case "promo":
        return <PromoPage promo={promo} planet={planet} bonuses={bonuses} boxes={boxes} quizzes={quizzes}/>
    case "flags":
        return <FlagsPage flags={flags}/>
    case "titles":
        return <TitlesPanel progression={progression}/>
    case "discord":
        return <DiscordMembersPanel alerts={alerts}/>
    case "rules":
        return <RulesPanel planet={planet}/>
    case "bonusRules":
        return <BonusRulesPanel bonuses={bonuses} boxes={boxes} quizzes={quizzes}/>
    case "antibotRules":
        return <AntibotRulesPanel antibot={antibot}/>
    case "missionRules":
        return <MissionRulesPanel missions={missions} flagMissions={flagMissions}/>
    case "coinRules":
        return <CoinRulesPanel coins={coins}/>
    case "schedule":
        return <SchedulePanel {...schedule}/>
    case "seasons":
        return <SeasonsPanel {...schedule}/>
    case "timeline":
        return <TimelinePanel gamemaster={gamemaster} planet={planet}/>
    }
}
