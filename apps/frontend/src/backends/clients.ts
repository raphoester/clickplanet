import {createPromiseClient} from "@connectrpc/connect"
import type {Config} from "@clickplanet/net/transport.ts"
import {clientTransport} from "./clientTransport.ts"
import {newAuthServiceClient} from "./turnstileSession.ts"
import {newFlagServiceClient} from "./flagsBackend.ts"
import {AlertsService} from "../gen/grpc/alerts/v1/alerts_connect.ts"
import {AntibotService} from "../gen/grpc/antibot/v1/antibot_connect.ts"
import {BonusService} from "../gen/grpc/bonuses/v1/bonuses_connect.ts"
import {BoxService} from "../gen/grpc/boxes/v1/boxes_connect.ts"
import {ChatService} from "../gen/grpc/chat/v1/chat_connect.ts"
import {ClickService} from "../gen/grpc/planet/v1/planet_connect.ts"
import {ClipsService} from "../gen/grpc/clips/v1/appearances_connect.ts"
import {CoinService} from "../gen/grpc/coins/v1/coins_connect.ts"
import {CosmeticService} from "../gen/grpc/shop/v1/cosmetics_connect.ts"
import {EmailService} from "../gen/grpc/promo/v1/emails_connect.ts"
import {FlagMissionService} from "../gen/grpc/flagmissions/v1/flagmissions_connect.ts"
import {FlagService} from "../gen/grpc/flags/v1/flags_connect.ts"
import {GamemasterService} from "../gen/grpc/gamemaster/v1/gamemaster_connect.ts"
import {GuideService} from "../gen/grpc/guides/v1/guides_connect.ts"
import {MissionService} from "../gen/grpc/missions/v1/missions_connect.ts"
import {PlayerService} from "../gen/grpc/player/v1/player_connect.ts"
import {ProgressionService} from "../gen/grpc/progression/v1/progression_connect.ts"
import {PromoService} from "../gen/grpc/promo/v1/promo_connect.ts"
import {QuizService} from "../gen/grpc/quizzes/v1/quizzes_connect.ts"
import {ScoringService} from "../gen/grpc/scoring/v1/scoring_connect.ts"
import {ShopService} from "../gen/grpc/shop/v1/shop_connect.ts"
import {WalletService} from "../gen/grpc/shop/v1/wallet_connect.ts"
import {SupportService} from "../gen/grpc/support/v1/support_connect.ts"

// The game shares one client per service and one transport per request policy.
// The home, archive and mail entry points import only the individual clients they need.
export function gameClients(config: Config) {
    const standard = clientTransport(config)
    const post = clientTransport(config, "post")
    const keepalive = clientTransport(config, "keepalive")
    return {
        alerts: createPromiseClient(AlertsService, standard),
        bonuses: createPromiseClient(BonusService, standard),
        boxes: createPromiseClient(BoxService, standard),
        chat: createPromiseClient(ChatService, standard),
        clicks: createPromiseClient(ClickService, standard),
        clips: createPromiseClient(ClipsService, standard),
        coins: createPromiseClient(CoinService, standard),
        cosmetics: createPromiseClient(CosmeticService, standard),
        emails: createPromiseClient(EmailService, standard),
        flags: createPromiseClient(FlagService, standard),
        gamemaster: createPromiseClient(GamemasterService, standard),
        guides: createPromiseClient(GuideService, standard),
        player: createPromiseClient(PlayerService, standard),
        progression: createPromiseClient(ProgressionService, standard),
        promo: createPromiseClient(PromoService, standard),
        quizzes: createPromiseClient(QuizService, standard),
        scoring: createPromiseClient(ScoringService, standard),
        shop: createPromiseClient(ShopService, standard),
        wallet: createPromiseClient(WalletService, standard),
        antibot: createPromiseClient(AntibotService, post),
        flagMissions: createPromiseClient(FlagMissionService, post),
        freshProgression: createPromiseClient(ProgressionService, post),
        missions: createPromiseClient(MissionService, post),
        support: createPromiseClient(SupportService, post),
        keepaliveChat: createPromiseClient(ChatService, keepalive),
        keepalivePlayer: createPromiseClient(PlayerService, keepalive),
        auth: newAuthServiceClient(config),
        freshFlags: newFlagServiceClient(config, true),
    }
}
