import {useEffect, useLayoutEffect, useMemo} from 'react';
import {create} from 'zustand';
import {Country, eventFlags} from '../domain/countries';
import {COUNTRY_STORAGE_KEY, resolveCountry} from './countryPreference';
import {currentTimeZone} from './visitorCountry';

type CountryStore = {
    country: Country
    preference: Country
    choose: (country: Country) => void
}

function readStoredCountry(): string | null {
    try {
        return window.localStorage.getItem(COUNTRY_STORAGE_KEY)
    } catch {
        return null
    }
}

const initial = resolveCountry(readStoredCountry(), currentTimeZone())
export const useCountry = create<CountryStore>()((set) => ({
    country: initial,
    preference: initial,
    choose: (country) => set(eventFlags.has(country.code) ? {country} : {country, preference: country}),
}))

// Consumers get the active flag on the same render as the room switch.
// The preference remains a legal first pledge for a different session.
export function usePlayingCountry(held: string | undefined): Country {
    const preference = useCountry(store => store.preference)
    const country = useMemo(() => held && held !== preference.code ? {code: held} : preference, [held, preference])
    useLayoutEffect(() => {
        const store = useCountry.getState()
        if (store.country.code !== country.code) store.choose(country)
    }, [country])
    useLayoutEffect(() => () => {
        const store = useCountry.getState()
        if (store.country !== store.preference) store.choose(store.preference)
    }, [])
    return country
}

// Kept from the page's first render, not on import: the home page and the front guide tell a first visit by its absence.
export function useKeepCountry(): void {
    const country = useCountry((store) => store.preference)

    useEffect(() => {
        try {
            window.localStorage.setItem(COUNTRY_STORAGE_KEY, JSON.stringify(country))
        } catch (e) {
            console.error("Could not persist the selected country", e)
        }
    }, [country])
}
