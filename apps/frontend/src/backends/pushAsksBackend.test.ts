import {describe, expect, it, vi} from "vitest"
import {AskPushResponse, Device} from "../gen/grpc/auth/v1/auth_pb.ts"
import {ConnectPushAsks} from "./pushAsksBackend.ts"
import {FakePushAsks} from "./fakePushAsks.ts"

describe("ConnectPushAsks", () => {
    it("asks with the device, as a page that prompts, and reads whether to show the card", async () => {
        const askPush = vi.fn(async () => new AskPushResponse({asked: true}))
        const backend = new ConnectPushAsks({askPush} as never)

        expect(await backend.ask("android")).toBe(true)
        expect(askPush).toHaveBeenCalledWith({device: Device.ANDROID, prompts: true})
    })

    it("sends the answer with the device", async () => {
        const answerPush = vi.fn(async () => ({}))
        const backend = new ConnectPushAsks({answerPush} as never)

        await backend.answer(false, "iphone")

        expect(answerPush).toHaveBeenCalledWith({yes: false, device: Device.IPHONE})
    })
})

describe("FakePushAsks", () => {
    it("asks until it is answered", async () => {
        const fake = new FakePushAsks()

        expect(await fake.ask()).toBe(true)
        await fake.answer(true, "desktop")
        expect(await fake.ask()).toBe(false)
        expect(fake.answers).toEqual([{yes: true, device: "desktop"}])
    })
})
