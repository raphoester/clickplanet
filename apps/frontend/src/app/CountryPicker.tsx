import {type ReactNode, useEffect, useId, useMemo, useState} from "react";
import {Country} from "../domain/countries.ts";
import {Allegiance, Lock, lockOf} from "../domain/allegiance.ts";
import {describeEnd} from "./endTime.ts";
import {AllegianceLockedError} from "../backends/backend.ts";
import SelectWithSearch from "./components/SelectWithSearch.tsx";
import {useMoveOffer} from "./moveOffer/moveOfferStore.ts";
import {useStanding} from "./knockout/standingStore.ts";
import {useFlags} from "./flags/flagsStore.ts";
import FlagSubmissionEntry from "./flags/FlagSubmissionEntry.tsx";
import {stands} from "../domain/standing.ts";
import {Key} from "../i18n/translator.ts";
import {t, translator} from "../i18n/page.ts";
import "./CountryPicker.css"

export type CountryPickerProps = {
    country: Country,
    setCountry: (country: Country) => Promise<void> | void,
    allegiance?: Allegiance,
    voidChoice?: ReactNode,
}

export const LOCKED_LINE: Key = "picker.lockedNow"

function ruleLineOf(lock: Lock | undefined, now: number): string {
    if (lock === undefined) return t("picker.onceAnHour")
    switch (lock.kind) {
        case "rules":
            return t(LOCKED_LINE)
        case "wait":
            return t("picker.onceAnHourNext", {time: describeEnd(lock.until, now)})
    }
}

export default function CountryPicker(props: CountryPickerProps) {
    const now = useNowUntilUnlocked(props.allegiance)
    const standing = useStanding((store) => store.standing)
    const catalog = useFlags((store) => store.catalog)
    const locked = lockOf(props.allegiance, now, standing)
    const status = useMoveOffer(store => store.status)
    const refresh = useMoveOffer(store => store.refresh)
    const choose = useMoveOffer(store => store.choose)
    const [moving, setMoving] = useState(false)
    const supporting = props.allegiance?.occupation?.supporting
    const canMove = status?.state === "available" && !locked && !supporting
    const moveLabel = useId()
    const moveLimit = useId()

    useEffect(() => { void refresh() }, [refresh, props.allegiance?.countryId, props.allegiance?.changeableAt])
    useEffect(() => { if (!canMove) setMoving(false) }, [canMove])

    const excluded = moving && canMove ? status.allHeldFor : undefined
    const values = useMemo(
        () => catalog.playableCodes()
            .filter((code) => code !== excluded && stands(standing, code))
            .map((code) => ({code, name: translator().country(code)}))
            .sort((a, b) => translator().compare(a.name, b.name)),
        [standing, catalog, excluded],
    )
    const [sending, setSending] = useState(false)
    const [failed, setFailed] = useState(false)

    const pick = async (country: Country) => {
        if (sending) return
        setSending(true)
        setFailed(false)
        try {
            if (moving) {
                if (canMove) choose(country.code)
                return
            }
            await props.setCountry(country)
        } catch (e) {
            if (!(e instanceof AllegianceLockedError)) {
                console.error("could not change country", e)
                setFailed(true)
            }
        } finally {
            setSending(false)
        }
    }

    if (supporting) return <>{props.voidChoice ?? <p className="country-picker-rule">{t("worldVoid.paused")}</p>}</>
    return <>
        {!moving && props.voidChoice}
        <p className="country-picker-rule" role="status">{ruleLineOf(locked, now)}</p>
        {canMove && <label className="country-picker-move panel-box">
            <input type="checkbox" className="check" checked={moving} onChange={event => setMoving(event.target.checked)}
                   aria-labelledby={moveLabel} aria-describedby={moveLimit}/>
            <span>
                <span id={moveLabel}>{status.allHeldFor ? t("moveOffer.choose", {tiles: status.tiles}) : t("moveOffer.chooseMixed")}</span>
                <small id={moveLimit}>{t("shop.move.limit")}</small>
            </span>
        </label>}
        {status?.state === "used" && <p className="country-picker-rule">{t("moveOffer.used")}</p>}
        {status?.state === "paused" && <p className="country-picker-rule">{t("moveOffer.paused")}</p>}
        {status?.state === "empty" && <p className="country-picker-rule">{t("moveOffer.empty")}</p>}
        {failed && <p className="country-picker-failed" role="alert">{t("picker.failed")}</p>}
        {locked
            ? <FlagSubmissionEntry/>
            : <div className="country-picker-list" aria-busy={sending || undefined}>
                <SelectWithSearch
                    onChange={(value) => pick({code: value.code})}
                    selected={values.find((value) => value.code === props.country.code)}
                    values={values}
                    footer={(search) => <FlagSubmissionEntry search={search}/>}
                    noMatch={(search) => <FlagSubmissionEntry search={search} unmatched/>}
                />
            </div>}
    </>
}

function useNowUntilUnlocked(allegiance: Allegiance | undefined): number {
    const [, setUnlocked] = useState(0)

    useEffect(() => {
        const left = (allegiance?.changeableAt ?? 0) - Date.now()
        if (left <= 0) return
        const timer = setTimeout(() => setUnlocked((n) => n + 1), left)
        return () => clearTimeout(timer)
    }, [allegiance])

    return Date.now()
}
