import {PromiseClient} from "@connectrpc/connect"
import {
    arbitrationAdmin,
    alertsAdmin, antibotAdmin, authAdmin, bonusesAdmin, boxesAdmin, chatAdmin, clipsAdmin, coinsAdmin, flagsAdmin, gamemasterAdmin, flagMissionsAdmin, planetAdmin, voidAdmin, playerAdmin,
    progressionAdmin, promoAdmin, publishingAdmin, quizzesAdmin, missionsAdmin, shopAdmin, supportAdmin, vandalsquadAdmin,
} from "./api.ts"
import {AdminService as AlertsAdminService} from "./gen/grpc/alerts/v1/admin_connect.ts"
import {AdminService as AntibotAdminService} from "./gen/grpc/antibot/v1/admin_connect.ts"
import {AdminService as ArbitrationAdminService} from "./gen/grpc/arbitration/v1/admin_connect.ts"
import {AdminService as AuthAdminService} from "./gen/grpc/auth/v1/admin_connect.ts"
import {AdminService as BonusesAdminService} from "./gen/grpc/bonuses/v1/admin_connect.ts"
import {AdminService as BoxesAdminService} from "./gen/grpc/boxes/v1/admin_connect.ts"
import {AdminService as ChatAdminService} from "./gen/grpc/chat/v1/admin_connect.ts"
import {AdminService as ClipsAdminService} from "./gen/grpc/clips/v1/admin_connect.ts"
import {AdminService as CoinsAdminService} from "./gen/grpc/coins/v1/admin_connect.ts"
import {AdminService as FlagsAdminService} from "./gen/grpc/flags/v1/admin_connect.ts"
import {AdminService as PlanetAdminService} from "./gen/grpc/planet/v1/admin_connect.ts"
import {AdminService as VoidAdminService} from "./gen/grpc/void/v1/admin_connect.ts"
import {AdminService as PlayerAdminService} from "./gen/grpc/player/v1/admin_connect.ts"
import {AdminService as ProgressionAdminService} from "./gen/grpc/progression/v1/admin_connect.ts"
import {AdminService as GamemasterAdminService} from "./gen/grpc/gamemaster/v1/admin_connect.ts"
import {AdminService as FlagMissionsAdminService} from "./gen/grpc/flagmissions/v1/admin_connect.ts"
import {AdminService as PromoAdminService} from "./gen/grpc/promo/v1/admin_connect.ts"
import {AdminService as PublishingAdminService} from "./gen/grpc/publishing/v1/admin_connect.ts"
import {AdminService as QuizzesAdminService} from "./gen/grpc/quizzes/v1/admin_connect.ts"
import {AdminService as MissionsAdminService} from "./gen/grpc/missions/v1/admin_connect.ts"
import {AdminService as ShopAdminService} from "./gen/grpc/shop/v1/admin_connect.ts"
import {AdminService as SupportAdminService} from "./gen/grpc/support/v1/admin_connect.ts"
import {AdminService as VandalsquadAdminService} from "./gen/grpc/vandalsquad/v1/admin_connect.ts"

// Each page takes the services it calls as these, so a test hands it FakeAdmin (fakeAdmin.ts) instead.
export type ChatAdmin = Pick<
    PromiseClient<typeof ChatAdminService>,
    "getMessage" | "listMessages" | "removeMessage" | "mute" | "unmute" | "getMute" | "listModeration"
>
export type AntibotAdmin = PromiseClient<typeof AntibotAdminService>
export type Decisions = Omit<PromiseClient<typeof ArbitrationAdminService>, "eraseDecision">
export type AlertsAdmin = PromiseClient<typeof AlertsAdminService>
// The rule sets of what a box caught or a right answer grants, and the sign-in refill.
export type BonusesAdmin = PromiseClient<typeof BonusesAdminService>
// The rule sets the boxes are offered by.
export type BoxesAdmin = PromiseClient<typeof BoxesAdminService>
// The rule sets the quizzes are asked by, and the bank's questions.
export type QuizzesAdmin = PromiseClient<typeof QuizzesAdminService>
// What a mission pays and a bonus costs in coins: one document, no sets. An account's coins and purchases; a grant or a
// take of them is the connector's.
export type CoinsAdmin = Pick<PromiseClient<typeof CoinsAdminService>, "getRules" | "saveRules" | "getCoins">
export type VoidAdmin = PromiseClient<typeof VoidAdminService>
export type PlanetAdmin = Omit<PromiseClient<typeof PlanetAdminService>, "streamReplay">
export type PlayerAdmin = PromiseClient<typeof PlayerAdminService>
export type ProgressionAdmin = PromiseClient<typeof ProgressionAdminService>
export type GamemasterAdmin = PromiseClient<typeof GamemasterAdminService>
// The rule sets a player's missions run by: whether they run, how many are done in a day and open at once.
export type MissionsAdmin = Pick<PromiseClient<typeof MissionsAdminService>, "getRules" | "saveRuleSet">
// The numbers a flag's mission is drawn with. The flag days are the connector's read.
export type FlagMissionsAdmin = Pick<PromiseClient<typeof FlagMissionsAdminService>, "getRules" | "saveRules">
export type ShopAdmin = PromiseClient<typeof ShopAdminService>
export type SupportAdmin = Pick<
    PromiseClient<typeof SupportAdminService>,
    "listNotes" | "answerNote" | "closeNote" | "listReports" | "decideReport" | "writeLetter" | "listLetters" | "closeLetter"
>

// The videos the operator posts by hand.
export type ClipsAdmin = Pick<PromiseClient<typeof ClipsAdminService>, "createVideoUpload" | "keepVideo" | "listVideos" | "removeVideo">

// Where the accounts came from, and the push asks, counted. Its sign-in and connection calls are App's and the Connect
// page's.
export type AuthAdmin = Pick<PromiseClient<typeof AuthAdminService>, "countArrivals" | "countPushAsks">

// The posts' numbers, a snapshot a day the server takes.
export type PublishingAdmin = Pick<PromiseClient<typeof PublishingAdminService>, "listSnapshots" | "listRows">

// The battle teasers: the background library and each rule set's cards. The teasers job's calls are not the page's.
export type PromoAdmin = Pick<
    PromiseClient<typeof PromoAdminService>,
    "createBackgroundUpload" | "keepBackground" | "listBackgrounds" | "removeBackground" | "getCards" | "saveCards"
>

// The swastikas the vandal squad flagged on the map.
export type VandalsquadAdmin = PromiseClient<typeof VandalsquadAdminService>

// The flags the game ships with and the ones opened since, which name a code the page does not.
export type FlagsAdmin = Omit<PromiseClient<typeof FlagsAdminService>, "reopenSubmission">

export type Clients = {
    decisions: Decisions,
    alerts: AlertsAdmin, antibot: AntibotAdmin, auth: AuthAdmin, bonuses: BonusesAdmin, boxes: BoxesAdmin, chat: ChatAdmin, coins: CoinsAdmin, planet: PlanetAdmin, invasion: VoidAdmin, player: PlayerAdmin,
    progression: ProgressionAdmin, gamemaster: GamemasterAdmin, flagMissions: FlagMissionsAdmin, shop: ShopAdmin, support: SupportAdmin, clips: ClipsAdmin,
    promo: PromoAdmin, publishing: PublishingAdmin, quizzes: QuizzesAdmin, missions: MissionsAdmin, vandalsquad: VandalsquadAdmin, flags: FlagsAdmin,
}

export const CLIENTS: Clients = {
    decisions: arbitrationAdmin,
    alerts: alertsAdmin, antibot: antibotAdmin, auth: authAdmin, bonuses: bonusesAdmin, boxes: boxesAdmin, chat: chatAdmin, coins: coinsAdmin, planet: planetAdmin, invasion: voidAdmin, player: playerAdmin,
    progression: progressionAdmin, gamemaster: gamemasterAdmin, flagMissions: flagMissionsAdmin, shop: shopAdmin, support: supportAdmin, clips: clipsAdmin,
    promo: promoAdmin, publishing: publishingAdmin, quizzes: quizzesAdmin, missions: missionsAdmin, vandalsquad: vandalsquadAdmin, flags: flagsAdmin,
}
