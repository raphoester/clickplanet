import {useState} from "react";
import type {MapView} from "@clickplanet/globe/domain/display.ts";
import {FeedbackBackend, PageContext} from "../../backends/support.ts";
import About from "../About.tsx";
import {AccountStore} from "../account/accountStore.ts";
import {useAccount} from "../account/useAccount.ts";
import {DiscordOffer} from "../alerts/useDiscordAlerts.ts";
import AttackAlertsSwitch from "../alerts/AttackAlertsSwitch.tsx";
import {WebPush} from "../alerts/webPush.ts";
import BuyMeACoffee from "../components/BuyMeACoffee.tsx";
import Choices from "@clickplanet/ui/Choices.tsx";
import {InfoIcon, MailIcon, ShareIcon} from "@clickplanet/ui/icons.tsx";
import Modal from "../components/Modal.tsx";
import Switch from "@clickplanet/ui/Switch.tsx";
import SoundSettingsPanel, {SoundSettingsPanelProps} from "../sound/SoundSettingsPanel.tsx";
import FeedbackModal from "../support/FeedbackModal.tsx";
import {pageContextOf} from "../support/pageContext.ts";
import {NO_GRAPHICS} from "@clickplanet/globe/graphicsReport.ts";
import {useDisplaySettings} from "./displaySettingsStore.ts";
import {VideoDot} from "../video/VideoTile.tsx";
import LanguagePicker from "./LanguagePicker.tsx";
import {t} from "../../i18n/page.ts";
import {Key} from "../../i18n/translator.ts";
import "./SettingsPlace.css"

export type SettingsPlaceProps = {
    sound?: SoundSettingsPanelProps,
    support: FeedbackBackend,
    account: AccountStore,
    pageContext?: () => PageContext,
    discord?: DiscordOffer,
    push?: WebPush,
    // The share screen, reached from here: it left the dock to give its spot to the clashes.
    share?: SettingsShare,
}

export type SettingsShare = {
    // The video of the flag's day is worth making: the dot the share tab wore.
    dot?: boolean,
    onOpen: () => void,
}

const pageAlone = () => pageContextOf(window, NO_GRAPHICS, false)

const MAP_VIEWS: {value: MapView, label: Key}[] = [
    {value: "big", label: "settings.mapViewBig"},
    {value: "split", label: "settings.mapViewSplit"},
    {value: "tiles", label: "settings.mapViewOff"},
]

export default function SettingsPlace({sound, support, account: accountStore, pageContext = pageAlone, discord, push, share}: SettingsPlaceProps) {
    const [open, setOpen] = useState<"feedback" | "about">()
    const close = () => setOpen(undefined)
    const display = useDisplaySettings()
    const account = useAccount(accountStore)

    return <div className="settings">
        {share && <button type="button" className="panel-box menu-tile settings-share" onClick={share.onOpen}>
            <ShareIcon size={22}/>
            <span>{t("menu.share")}</span>
            {share.dot && <VideoDot/>}
        </button>}
        <ul className="switch-list panel-box">
            <li className="settings-choices">
                <LanguagePicker/>
            </li>
            <li className="settings-choices">
                <Choices label={t("settings.countryFlags")}
                         options={MAP_VIEWS.map(({value, label}) => ({value, label: t(label)}))}
                         picked={display.mapView}
                         onPick={display.setMapView}/>
            </li>
            <li>
                <Switch label={t("settings.hdGraphics")}
                        checked={display.rendering === "sharp"}
                        onChange={(on) => display.setRendering(on ? "sharp" : "soft")}/>
            </li>
            <li>
                <Switch label={t("settings.clickEffects")}
                        checked={display.clickEffects}
                        onChange={display.setClickEffects}/>
            </li>
            {push && <AttackAlertsSwitch push={push}/>}
            <li>
                <Switch label={t("settings.playerTags")}
                        checked={display.playerTags}
                        onChange={display.setPlayerTags}/>
            </li>
        </ul>
        {sound && <SoundSettingsPanel {...sound}/>}

        <div className="settings-foot">
            <button type="button"
                    className="button button-secondary settings-foot-button"
                    onClick={() => setOpen("feedback")}>
                <MailIcon size={22}/>
                <span>{t("settings.feedback")}</span>
            </button>
            <button type="button"
                    className="button button-secondary settings-foot-button"
                    onClick={() => setOpen("about")}>
                <InfoIcon size={22}/>
                <span>{t("settings.about")}</span>
            </button>
        </div>

        {open === "about" && <Modal title={t("settings.aboutTitle")}
                                    footer={<BuyMeACoffee/>}
                                    onClose={close}>
            <About discord={discord}/>
        </Modal>}

        {open === "feedback" && <FeedbackModal support={support}
                                               pageContext={pageContext}
                                               hasEmail={account.kind === "ready" && account.me.hasEmail === true}
                                               onClose={close}/>}
    </div>
}
