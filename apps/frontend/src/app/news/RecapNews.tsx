import {LossRecap} from "../../backends/lossRecaps.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import "./BombNews.css"
import "./RecapNews.css"

export type RecapNewsProps = {
    recap: LossRecap
    flag: string
    strikeBack: (tile: number) => void
    onDone: () => void
}

export default function RecapNews({recap, flag, strikeBack, onDone}: RecapNewsProps) {
    const names = translator()
    const go = (tile: number) => {
        strikeBack(tile)
        onDone()
    }

    return <div className="bomb-news recap-news" role="status" aria-live="polite">
        <div className="recap-news-card panel">
            <div className="recap-news-head">
                <span className="display recap-news-title">{t("news.recap.title")}</span>
                <button type="button" className="icon-button recap-news-close" aria-label={t("common.close")} onClick={onDone}>
                    <CloseIcon/>
                </button>
            </div>
            <p className="recap-news-lost">
                <CountryFlag code={flag}/>
                <span>{rich("news.recap.lost", {flag: <strong>{names.country(flag)}</strong>, tiles: recap.tiles})}</span>
            </p>
            <ul className="recap-news-takers">
                {recap.takers.map((taker) => <li key={taker.flag}>
                    <button type="button" className="panel-box recap-news-taker" onClick={() => go(taker.tile)}>
                        <span className="recap-news-who">
                            <CountryFlag code={taker.flag}/>
                            <span className="recap-news-name">{names.country(taker.flag)}</span>
                        </span>
                        <span className="chip chip-display chip-loss recap-news-tiles">{t("news.recap.taken", {tiles: taker.tiles})}</span>
                    </button>
                </li>)}
            </ul>
            <button type="button" className="button button-action recap-news-strike"
                    onClick={() => go(recap.takers[0].tile)}>
                <Art name="target" size={26}/>
                {t("news.recap.strikeBack")}
            </button>
        </div>
    </div>
}
