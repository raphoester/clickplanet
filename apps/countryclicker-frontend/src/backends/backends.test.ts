import {Code, ConnectError} from "@connectrpc/connect"
import {describe, expect, it, vi} from "vitest"
import {Timestamp} from "@bufbuild/protobuf"
import {
    BombDropped,
    BoxLooted,
    ChargeKind,
    Charges,
    BotDifficulty,
    MapSize,
    EndReason,
    FullRefusal,
    HeldRefusal,
    KnockedOut,
    KnockOut,
    MatchEnded,
    MatchEvent,
    MatchState,
    Phase,
    RangeRefusal,
    ReachRefusal,
    ClickBudget,
    Room,
    RoomSettings,
    Seat,
    SeatResult,
    SettingsOffer,
    RefillUsed,
    ShieldPlaced,
    Standing,
    TileShields,
    TilesClaimed,
    VirusRefusal,
} from "../gen/grpc/matches/v1/matches_pb.ts"
import {ChatMessage} from "../gen/grpc/chat/v1/chat_pb.ts"
import {
    bombingOf,
    chatFailureOf,
    budgetOf,
    chatMessageOf,
    clickedOf,
    infectingOf,
    leavingOf,
    listingOf,
    once,
    refusalOf,
    resultOf,
    seatingOf,
    refillingOf,
    shieldingOf,
    updateOf,
    wireSettingsOf,
} from "./backends.ts"

describe("chatFailureOf", () => {
    it("names a message too fast, a bad text, no seat in the room, or else failed", () => {
        expect(chatFailureOf(new ConnectError("slow", Code.ResourceExhausted))).toBe("rate-limited")
        expect(chatFailureOf(new ConnectError("invalid chat message", Code.InvalidArgument))).toBe("rejected")
        expect(chatFailureOf(new ConnectError("kicked", Code.PermissionDenied))).toBe("not-seated")
        expect(chatFailureOf(new ConnectError("down", Code.Unavailable))).toBe("failed")
    })
})

describe("chatMessageOf", () => {
    it("reads a message with its sender's guest id", () => {
        const sentAt = new Date("2026-12-08T12:00:00Z")
        expect(chatMessageOf(new ChatMessage({
            id: "m1", sentAt: Timestamp.fromDate(sentAt), guest: "g1", name: "Ada", text: "gg", mine: true,
        }))).toEqual({id: "m1", sentAt: sentAt.getTime(), guest: "g1", name: "Ada", text: "gg", mine: true})
    })
})

describe("bombingOf and infectingOf", () => {
    it("tell a bomb too far from the bomber's land, and a virus on its own land", () => {
        expect(bombingOf(new ConnectError("far", Code.FailedPrecondition, undefined, [new RangeRefusal()]))).toEqual({kind: "refused", far: true})
        expect(bombingOf(new ConnectError("none", Code.FailedPrecondition))).toEqual({kind: "refused", far: false})
        expect(infectingOf(new ConnectError("own", Code.FailedPrecondition, undefined, [new VirusRefusal()]))).toEqual({kind: "refused", refusal: "own"})
        expect(infectingOf(new ConnectError("far", Code.FailedPrecondition, undefined, [new ReachRefusal()]))).toEqual({kind: "refused", refusal: "reach"})
        expect(() => bombingOf(new ConnectError("down", Code.Unavailable))).toThrow()
    })
})

describe("shieldingOf", () => {
    it("takes ClickPlanet's refusals of a shield, a tile not yours or full and none held, and throws anything else", () => {
        expect(shieldingOf(new ConnectError("not yours", Code.FailedPrecondition))).toEqual({kind: "refused"})
        expect(shieldingOf(new ConnectError("none held", Code.NotFound))).toEqual({kind: "refused"})
        expect(() => shieldingOf(new ConnectError("down", Code.Unavailable))).toThrow()
    })
})

describe("refillingOf", () => {
    it("is refused with the clicks full or no refill held, and throws on anything else", () => {
        expect(refillingOf(new ConnectError("full", Code.FailedPrecondition))).toEqual({kind: "refused"})
        expect(refillingOf(new ConnectError("none held", Code.NotFound))).toEqual({kind: "refused"})
        expect(() => refillingOf(new ConnectError("down", Code.Unavailable))).toThrow()
    })
})

describe("clickedOf", () => {
    it("reads the budget a click with none left was refused with, on the page's clock", () => {
        const told = new ClickBudget({tokens: 0.5, capacity: 45, refillPerSecond: 2})
        const before = performance.now()

        const clicked = clickedOf(new ConnectError("no clicks left", Code.ResourceExhausted, undefined, [told]))

        expect(clicked.refusal).toBe("spent")
        expect(clicked.budget).toMatchObject({tokens: 0.5, capacity: 45, perSecond: 2})
        expect(clicked.budget?.readAt).toBeGreaterThanOrEqual(before)
    })

    it("holds no budget for another refusal", () => {
        expect(clickedOf(new ConnectError("far", Code.FailedPrecondition, undefined, [new ReachRefusal()]))).toEqual({refusal: "reach", budget: undefined})
        expect(budgetOf(undefined)).toBeUndefined()
    })
})

describe("refusalOf", () => {
    it("names a click with none left, out of reach, on a tile already yours, or else missed", () => {
        expect(refusalOf(new ConnectError("no clicks left", Code.ResourceExhausted, undefined, [new ClickBudget({tokens: 0.5, capacity: 45})]))).toBe("spent")
        expect(refusalOf(new ConnectError("far", Code.FailedPrecondition, undefined, [new ReachRefusal()]))).toBe("reach")
        expect(refusalOf(new ConnectError("yours", Code.FailedPrecondition, undefined, [new HeldRefusal()]))).toBe("held")
        expect(refusalOf(new ConnectError("not playing", Code.FailedPrecondition))).toBe("other")
        expect(refusalOf(new ConnectError("broken", Code.Internal))).toBe("other")
    })

    it("tells a rate limit, which carries no budget, from a seat with no click left", () => {
        expect(refusalOf(new ConnectError("too many clicks", Code.ResourceExhausted))).toBe("limited")
    })

    it("names an answer that never came, which may have landed", () => {
        expect(refusalOf(new ConnectError("gone", Code.Unavailable))).toBe("lost")
        expect(refusalOf(new ConnectError("slow", Code.DeadlineExceeded))).toBe("lost")
        expect(refusalOf(new Error("click 3 failed after 5 attempts"))).toBe("lost")
    })
})

describe("once", () => {
    it("makes the call once however many ask, as StrictMode's second effect does", async () => {
        const call = vi.fn(() => Promise.resolve("guest"))
        const guest = once(call)

        const [first, second] = await Promise.all([guest(), guest()])

        expect([first, second, await guest()]).toEqual(["guest", "guest", "guest"])
        expect(call).toHaveBeenCalledOnce()
    })

    it("makes the call again after it failed", async () => {
        const call = vi.fn().mockRejectedValueOnce(new Error("down")).mockResolvedValueOnce("guest")
        const guest = once(call)

        await expect(guest()).rejects.toThrow("down")

        expect(await guest()).toBe("guest")
    })
})

describe("seatingOf", () => {
    it("names a full flag, a match already playing and a room gone", () => {
        expect(seatingOf(new ConnectError("full", Code.ResourceExhausted, undefined, [new FullRefusal()]))).toEqual({kind: "full"})
        expect(seatingOf(new ConnectError("started", Code.FailedPrecondition))).toEqual({kind: "started"})
        expect(seatingOf(new ConnectError("gone", Code.NotFound))).toEqual({kind: "gone"})
    })

    it("tells a rate limit, which carries no detail, from a full flag", () => {
        expect(seatingOf(new ConnectError("too many calls to the rooms", Code.ResourceExhausted))).toEqual({kind: "limited"})
    })

    it("throws anything else", () => {
        expect(() => seatingOf(new ConnectError("down", Code.Unavailable))).toThrow()
    })
})

describe("leavingOf", () => {
    it("names a match already playing, and leaves a room with no seat or gone", () => {
        expect(leavingOf(new ConnectError("started", Code.FailedPrecondition))).toEqual({kind: "started"})
        expect(leavingOf(new ConnectError("no seat", Code.PermissionDenied))).toEqual({kind: "left"})
        expect(leavingOf(new ConnectError("gone", Code.NotFound))).toEqual({kind: "left"})
    })

    it("throws anything else", () => {
        expect(() => leavingOf(new ConnectError("down", Code.Unavailable))).toThrow()
    })
})

describe("listingOf", () => {
    it("reads a room of the list", () => {
        const ends = new Date("2026-12-08T12:00:00Z")
        const room = new Room({
            matchId: "m", phase: Phase.COUNTDOWN, countdownEndsAt: Timestamp.fromDate(ends), seatCount: 12,
            seatsPerNation: 3, nations: [{flag: "fr", humans: 2}], humans: 2, matchLength: {seconds: 300n}, stopped: true,
            mapSize: MapSize.BIG,
        })
        expect(listingOf(room)).toEqual({
            id: "m", phase: "countdown", countdownEndsAt: ends, seatCount: 12, seatsPerNation: 3, lengthMs: 300_000, size: "big",
            stopped: true, nations: [{flag: "fr", humans: 2}], humans: 2,
        })
    })
})

describe("the owner's settings", () => {
    it("reads the offer and the room's settings from a state", () => {
        const state = new MatchState({
            matchId: "m", board: "d100", phase: Phase.COUNTDOWN, owner: true, stopped: true, matchLength: {seconds: 180n},
            botDifficulty: BotDifficulty.HARD, seatCount: 6, seatsPerNation: 2, mapSize: MapSize.TINY,
            knockOut: KnockOut.TAKER,
            seats: [new Seat({index: 0, name: "Ada", guest: "g1", owner: true}), new Seat({index: 1, name: "Bo", guest: "g2"})],
            offer: new SettingsOffer({
                matchLengths: [{seconds: 180n}, {seconds: 600n}],
                seatPlans: [{seatCount: 6, seatsPerNation: 2}],
                botDifficulties: [BotDifficulty.EASY, BotDifficulty.HARD],
                mapSizes: [MapSize.TINY, MapSize.HUGE],
                knockOuts: [KnockOut.BLANK, KnockOut.TAKER],
            }),
        })
        const update = updateOf(new MatchEvent({event: {case: "state", value: state}}))

        expect(update?.kind === "state" && update.match).toMatchObject({
            lengthMs: 180_000, bots: "hard", size: "tiny", knockOut: "taker", stopped: true,
            seats: [{name: "Ada", owner: true}, {name: "Bo", owner: false}],
            offer: {lengthsMs: [180_000, 600_000], plans: [{seatCount: 6, seatsPerNation: 2}], difficulties: ["easy", "hard"],
                sizes: ["tiny", "huge"], knockOuts: ["blank", "taker"]},
        })
    })

    it("sends the settings the owner picked", () => {
        const settings = {lengthMs: 300_000, seatCount: 8, seatsPerNation: 4, bots: "easy", size: "huge", knockOut: "taker"} as const
        expect(wireSettingsOf(settings)).toEqual(new RoomSettings({
            matchLength: {seconds: 300n}, seatCount: 8, seatsPerNation: 4, botDifficulty: BotDifficulty.EASY, mapSize: MapSize.HUGE,
            knockOut: KnockOut.TAKER,
        }))
    })
})

describe("updateOf", () => {
    it("reads a state, with no seat for a caller who has none", () => {
        const state = new MatchState({matchId: "m", board: "d100", phase: Phase.PLAYING, owners: new Uint8Array([0, 1]), version: 7n})
        const update = updateOf(new MatchEvent({event: {case: "state", value: state}}))
        expect(update?.kind).toBe("state")
        if (update?.kind !== "state") return
        expect(update.match.phase).toBe("playing")
        expect(update.match.version).toBe(7)
        expect(update.match.you).toBeUndefined()
    })

    it("reads the caller's seat", () => {
        const state = new MatchState({matchId: "m", phase: Phase.COUNTDOWN, you: 0})
        const update = updateOf(new MatchEvent({event: {case: "state", value: state}}))
        expect(update?.kind === "state" && update.match.you).toBe(0)
    })

    it("reads a take, with the land it cut off", () => {
        const update = updateOf(new MatchEvent({event: {case: "tileTaken", value: {tile: 3, owner: 2, seat: 4, version: 9n, cut: [5, 6]}}}))
        expect(update).toEqual({kind: "take", take: {tile: 3, owner: 2, seat: 4, version: 9, shields: 0, cut: [5, 6]}})
    })

    it("reads a bomb whole: its blank, its strikes and the bombs left", () => {
        const update = updateOf(new MatchEvent({
            event: {
                case: "bombDropped",
                value: new BombDropped({
                    tile: 7, seat: 2, version: 12n, cleared: [6, 8], struck: [new TileShields({tile: 9, shields: 4})], bombs: 0, cut: [10],
                }),
            },
        }))
        expect(update).toEqual({
            kind: "blast", blast: {tile: 7, seat: 2, version: 12, cleared: [6, 8], struck: [{tile: 9, shields: 4}], bombs: 0, cut: [10]},
        })
    })

    it("reads a knock-out whole: its land to the taker, and the land the hand-over cut off", () => {
        const update = updateOf(new MatchEvent({
            event: {
                case: "knockedOut",
                value: new KnockedOut({nation: 1, by: 0, seat: 2, tile: 7, version: 13n, land: KnockOut.TAKER, taken: [6, 8], cut: [9]}),
            },
        }))
        expect(update).toEqual({kind: "knockOut", knockOut: {nation: 1, by: 0, seat: 2, tile: 7, version: 13, taken: [6, 8], cleared: [], cut: [9]}})
    })

    it("reads a knock-out that blanked the land", () => {
        const update = updateOf(new MatchEvent({
            event: {case: "knockedOut", value: new KnockedOut({nation: 1, by: 0, seat: 2, tile: 7, version: 13n, land: KnockOut.BLANK, cleared: [6, 8]})},
        }))
        expect(update).toEqual({kind: "knockOut", knockOut: {nation: 1, by: 0, seat: 2, tile: 7, version: 13, taken: [], cleared: [6, 8], cut: []}})
    })

    it("reads a charge's claim whole", () => {
        const update = updateOf(new MatchEvent({
            event: {
                case: "tilesClaimed",
                value: new TilesClaimed({
                    kind: ChargeKind.VIRUS, seat: 1, tile: 5, version: 14n, tiles: [{tile: 5, owner: 2, seat: 1, version: 14n}],
                    infected: [5], ended: false, charges: new Charges({bombs: 1, spreadClicks: 4}), cut: [7],
                }),
            },
        }))
        expect(update).toEqual({
            kind: "claim",
            claim: {
                kind: "virus", seat: 1, tile: 5, version: 14, takes: [{tile: 5, owner: 2, seat: 1, version: 14, shields: 0, cut: []}],
                infected: [5], ended: false, charges: {refill: 0, spread: 4, enclose: 0, shield: 0, virus: 0, bomb: 1}, cut: [7],
            },
        })
    })

    it("reads a box looted and the boxes dropped", () => {
        const looted = updateOf(new MatchEvent({
            event: {case: "boxLooted", value: new BoxLooted({tile: 3, seat: 0, kind: ChargeKind.ENCLOSE, gained: 2, charges: new Charges({enclosures: 2})})},
        }))
        expect(looted).toEqual({kind: "loot", loot: {tile: 3, seat: 0, kind: "enclose", gained: 2, charges: {refill: 0, spread: 0, enclose: 2, shield: 0, virus: 0, bomb: 0}}})
        expect(updateOf(new MatchEvent({event: {case: "boxesDropped", value: {tiles: [4, 9]}}}))).toEqual({kind: "dropped", tiles: [4, 9]})
    })

    it("reads a box of shields, and a shield placed with the tile's count and the seat's charges", () => {
        const looted = updateOf(new MatchEvent({
            event: {case: "boxLooted", value: new BoxLooted({tile: 3, seat: 0, kind: ChargeKind.SHIELD, gained: 4, charges: new Charges({shields: 4})})},
        }))
        expect(looted).toEqual({kind: "loot", loot: {tile: 3, seat: 0, kind: "shield", gained: 4, charges: {refill: 0, spread: 0, enclose: 0, shield: 4, virus: 0, bomb: 0}}})
        const placed = updateOf(new MatchEvent({
            event: {case: "shieldPlaced", value: new ShieldPlaced({tile: 7, seat: 1, version: 21n, shields: 2, charges: new Charges({shields: 3})})},
        }))
        expect(placed).toEqual({
            kind: "placement",
            placement: {tile: 7, seat: 1, version: 21, shields: 2, charges: {refill: 0, spread: 0, enclose: 0, shield: 3, virus: 0, bomb: 0}},
        })
    })

    it("reads a refill used and a refill looted", () => {
        const used = updateOf(new MatchEvent({
            event: {case: "refillUsed", value: new RefillUsed({seat: 2, charges: new Charges({refills: 1, bombs: 1})})},
        }))
        expect(used).toEqual({
            kind: "refill",
            refill: {seat: 2, charges: {refill: 1, spread: 0, enclose: 0, shield: 0, virus: 0, bomb: 1}},
        })
        const looted = updateOf(new MatchEvent({
            event: {case: "boxLooted", value: {tile: 3, seat: 0, kind: ChargeKind.REFILL, gained: 1, charges: new Charges({refills: 1})}},
        }))
        expect(looted).toEqual({kind: "loot", loot: {tile: 3, seat: 0, kind: "refill", gained: 1, charges: {refill: 1, spread: 0, enclose: 0, shield: 0, virus: 0, bomb: 0}}})
    })

    it("skips a heartbeat", () => {
        expect(updateOf(new MatchEvent({event: {case: "heartbeat", value: {}}}))).toBeUndefined()
    })
})

describe("resultOf", () => {
    it("reads the whole result: the nations with their flags, every seat ranked, and yours", () => {
        const result = resultOf(new MatchEnded({
            winner: 1,
            ranking: [new Standing({nation: 1, tiles: 40, flag: "jp"}), new Standing({nation: 0, tiles: 12, flag: "fr"})],
            seats: [
                new SeatResult({seat: 3, name: "Bot 3", nation: 1, bot: true, taken: 30, nationRank: 1, matchRank: 1}),
                new SeatResult({seat: 0, name: "Ada", nation: 0, taken: 9, nationRank: 1, matchRank: 2}),
            ],
            you: 0,
            reason: EndReason.LAST_STANDING,
        }))

        expect(result).toEqual({
            reason: "lastStanding",
            winner: 1,
            ranking: [{nation: 1, tiles: 40, flag: "jp"}, {nation: 0, tiles: 12, flag: "fr"}],
            seats: [
                {seat: 3, name: "Bot 3", nation: 1, bot: true, taken: 30, nationRank: 1, matchRank: 1},
                {seat: 0, name: "Ada", nation: 0, bot: false, taken: 9, nationRank: 1, matchRank: 2},
            ],
            you: 0,
        })
    })

    it("has no seat of yours for a caller who had none", () => {
        expect(resultOf(new MatchEnded({winner: 0})).you).toBeUndefined()
    })
})

describe("a refused save of the room's settings", () => {
    it("tells the room's refusal from the rate limit, and throws the rest", async () => {
        const {settingsSavingOf} = await import("./backends.ts")
        expect(settingsSavingOf(new ConnectError("seated", Code.FailedPrecondition))).toEqual({kind: "refused"})
        expect(settingsSavingOf(new ConnectError("too many", Code.ResourceExhausted))).toEqual({kind: "limited"})
        expect(() => settingsSavingOf(new ConnectError("gone", Code.Unavailable))).toThrow()
    })
})
