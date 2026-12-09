import {ChatAuthor} from "@clickplanet/ui/chat/ChatLog.tsx";
import {Nameplate} from "../../backends/nameplates.ts";
import {nameOf, paintOf} from "../nameplates/nameplate.ts";
import {Unnamed} from "../nameplates/nameplatesStore.ts";
import {authorStyle, quoteStyle} from "./authorStyle.ts";

// Its name, its color and whether its links are links, as the nameplates say.
export function authorOf(nameplate: Nameplate | Unnamed | undefined): ChatAuthor {
    const painted = paintOf(nameplate)
    return {
        name: nameOf(nameplate),
        // Not read yet is a guest until it is: a guest's links are words.
        links: nameplate === null ? true : !(nameplate?.guest ?? true),
        gone: !nameplate,
        style: authorStyle(painted),
        quoteStyle: quoteStyle(painted),
    }
}
