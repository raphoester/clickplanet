import {describe, expect, it} from "vitest"
import {ANTHEMS} from "../app/anthem/anthemsAsset.ts"
import {CLIP_ANTHEMS} from "./clipAnthemsAsset.ts"
import {musicOf} from "./music.ts"

describe("the music a clip plays", () => {
    it("credits the excerpt of Antarctica's track in the post", () => {
        expect(musicOf("aq", 22)).toMatchObject({
            url: ANTHEMS.aq.url, title: "Aurora", whose: "Antarctica", code: "aq",
            credit: "Aurora by Scott Buckley — https://www.scottbuckley.com.au/library/aurora/ — "
                + "CC BY 4.0 https://creativecommons.org/licenses/by/4.0/ (excerpt)",
        })
    })

    it("keeps a caption written for a clip-only recording and leaves public-domain music uncredited", () => {
        expect(musicOf("nr", 22)?.credit).toBe(CLIP_ANTHEMS.nr.credit)
        expect(musicOf("fr", 22)?.credit).toBeUndefined()
    })
})
