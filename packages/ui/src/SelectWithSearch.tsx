import {KeyboardEvent, ReactNode, useEffect, useRef, useState} from "react";
import {matchesSearch, type Value, visibleOptions} from "./visibleOptions.ts";
import {SearchIcon} from "./icons.tsx";
import CountryFlag from "./CountryFlag.tsx";
import "./SelectWithSearch.css"

type SelectWithSearchProps = {
    // None: the list holds only the values.
    selected?: Value,
    values: Value[],
    onChange: (value: Value) => void
    // Under the list, given the search, unless it matches no value: then what the search found none for, under it.
    footer?: (search: string) => ReactNode
    noMatch?: (search: string) => ReactNode
    // The values that cannot be chosen: listed last, greyed.
    disabled?: ReadonlySet<string>
    // What a row says at its end, after the name: why it cannot be chosen.
    note?: (value: Value) => ReactNode
    // The flag in front of a name: the shared one, unless the app has flags of its own.
    flag?: (code: string) => ReactNode
    // The names of the search field and of the list, in the page's language, and its locale, for the search.
    labels: {search: string, country: string}
    locale: string
}

const NONE: ReadonlySet<string> = new Set()
const sharedFlag = (code: string) => <CountryFlag code={code}/>

export default function SelectWithSearch(props: SelectWithSearchProps) {
    const [search, setSearch] = useState("")
    const listRef = useRef<HTMLDivElement>(null)

    const disabled = props.disabled ?? NONE
    const flag = props.flag ?? sharedFlag
    const optionsFor = (typed: string) => enabledFirst(visibleOptions(props.values, props.selected, typed, props.locale), disabled)
    const options = optionsFor(search)
    const unmatched = search.trim() !== "" && !props.values.some((v) => matchesSearch(v, search, props.locale))

    // A disabled value selected leaves the cursor on the first one that can be chosen.
    const [activeCode, setActiveCode] = useState<string | undefined>(
        props.selected !== undefined && !disabled.has(props.selected.code) ? props.selected.code : options[0]?.code,
    )
    const activeIndex = Math.max(options.findIndex((v) => v.code === activeCode), 0)
    const activeOption: Value | undefined = options[activeIndex]

    useEffect(() => {
        const active = listRef.current?.querySelector("[data-active=true]")
        active?.scrollIntoView?.({block: "nearest"})
    }, [activeCode, options.length])

    const choose = (value: Value) => {
        if (disabled.has(value.code)) return
        setSearch("")
        setActiveCode(value.code)
        props.onChange(value)
    }

    const handleSearchChange = (next: string) => {
        setSearch(next)
        const nextOptions = optionsFor(next)
        const cursor = next.trim() === ""
            ? props.selected ?? nextOptions[0]
            : nextOptions.find((v) => matchesSearch(v, next, props.locale)) ?? props.selected
        setActiveCode(cursor?.code)
    }

    const handleNavigationKey = (event: KeyboardEvent<HTMLElement>): boolean => {
        if (options.length === 0) return false

        const moveTo = (index: number) => setActiveCode(options[index].code)

        switch (event.key) {
            case "ArrowDown":
                moveTo(Math.min(activeIndex + 1, options.length - 1))
                return true
            case "ArrowUp":
                moveTo(Math.max(activeIndex - 1, 0))
                return true
            case "Home":
                moveTo(0)
                return true
            case "End":
                moveTo(options.length - 1)
                return true
            case "Enter":
                if (activeOption) choose(activeOption)
                return true
        }
        return false
    }

    const handleListKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        if (event.key === " " && activeOption) {
            event.preventDefault()
            choose(activeOption)
            return
        }
        if (handleNavigationKey(event)) event.preventDefault()
    }

    const handleSearchKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
        if (handleNavigationKey(event)) event.preventDefault()
    }

    return <div className="select-with-search">
        <div className="input-search-field">
            <SearchIcon/>
            <input
                type="text"
                placeholder={props.labels.search}
                value={search}
                onChange={(event) => handleSearchChange(event.target.value)}
                onKeyDown={handleSearchKeyDown}
                className="field input-search"
                autoComplete="off"
            />
        </div>
        {unmatched && props.noMatch?.(search)}
        <div
            ref={listRef}
            role="listbox"
            tabIndex={0}
            aria-label={props.labels.country}
            aria-activedescendant={activeOption && `country-option-${activeOption.code}`}
            onKeyDown={handleListKeyDown}
            className="input-select">
            {options.map((v) => {
                const note = props.note?.(v)
                const noted = note !== undefined && note !== null && note !== false
                return (
                    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/interactive-supports-focus
                    <div
                        id={`country-option-${v.code}`}
                        className={noted ? "input-select-option input-select-option--noted" : "input-select-option"}
                        key={v.code}
                        role="option"
                        aria-selected={v.code === props.selected?.code}
                        aria-disabled={disabled.has(v.code) || undefined}
                        data-active={v.code === activeOption?.code}
                        onClick={() => choose(v)}>
                        {flag(v.code)}
                        {noted ? <span className="input-select-name">{v.name}</span> : v.name}
                        {noted && <span className="input-select-note">{note}</span>}
                    </div>
                )
            })}
        </div>
        {!unmatched && props.footer?.(search)}
    </div>
}

function enabledFirst(values: Value[], disabled: ReadonlySet<string>): Value[] {
    if (disabled.size === 0) return values
    return [...values.filter((v) => !disabled.has(v.code)), ...values.filter((v) => disabled.has(v.code))]
}
