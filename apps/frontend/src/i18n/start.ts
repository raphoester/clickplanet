import {loadDisplayFace} from "./displayFace.ts"
import {ChosenLanguage, chosenLanguage, directionOf} from "./languages.ts"
import {translatorFor} from "./load.ts"
import {speak} from "./page.ts"
import {readPickedLanguage} from "./pickedLanguage.ts"
import {ENGLISH_TRANSLATOR, Translator} from "./translator.ts"

function browserLanguages(): readonly string[] {
    return navigator.languages ?? [navigator.language]
}

// The pick kept, then the browser's.
export function pageLanguage(): ChosenLanguage {
    return chosenLanguage({picked: readPickedLanguage(), browser: browserLanguages()})
}

// The page's language, before it draws. A file that does not load leaves the page in English.
export async function speakChosenLanguage(): Promise<Translator> {
    const {language} = pageLanguage()
    const translator = await translatorFor(language, browserLanguages()).catch((e) => {
        console.error(`The ${language} lines did not load: the page speaks English`, e)
        return ENGLISH_TRANSLATOR
    })
    speak(translator)
    document.documentElement.lang = translator.language
    document.documentElement.dir = directionOf(translator.language)
    loadDisplayFace(translator.language)
    return translator
}
