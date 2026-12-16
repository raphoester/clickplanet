import {describe, expect, it} from "vitest"
import {Guide, Mark} from "../gen/grpc/guides/v1/guides_pb.ts"
import {markOf} from "./guidesBackend.ts"

describe("the account's clash guides", () => {
    it.each([
        [Guide.CLASH, "clash"],
        [Guide.LOOP_CLASH, "loopClash"],
        [Guide.FLAG_CLASH, "flagClash"],
    ] as const)("keeps a separate mode mark for %s", (guide, name) => {
        expect(markOf(new Mark({guide, key: "mode", atUnixMs: 1200n}))).toEqual({guide: name, key: "mode", at: 1200})
    })
})
