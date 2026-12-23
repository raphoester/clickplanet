import countriesData from "../../static/countries/countries.json";

// The flags the game ships with, by code: the server's list adds the ones opened since (flags.ts). Their names are the
// page's language's: translator().country(code).
export const Countries: ReadonlyMap<string, Country> = new Map(Object.keys(countriesData).map((code) => [code, {code}]));

export type Country = {
    code: string
}

// These flags have an identity and a chat room, but can only be joined
// through their event. Never put them in the country picker or share links.
export const VOID_FLAG = "void"
export const eventFlags: ReadonlyMap<string, string> = new Map([[VOID_FLAG, "Void"]])
