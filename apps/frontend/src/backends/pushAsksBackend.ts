import {PromiseClient} from "@connectrpc/connect"
import {AuthService} from "../gen/grpc/auth/v1/auth_connect.ts"
import {Device as WireDevice} from "../gen/grpc/auth/v1/auth_pb.ts"
import {Device, PushAsks} from "./pushAsks.ts"

const TO_WIRE: Record<Device, WireDevice> = {
    android: WireDevice.ANDROID,
    iphone: WireDevice.IPHONE,
    desktop: WireDevice.DESKTOP,
    other: WireDevice.OTHER,
}

// The session cookie names the account, as for every call of auth's.
export class ConnectPushAsks implements PushAsks {
    constructor(private readonly client: PromiseClient<typeof AuthService>) {
    }

    // The page asks only where the browser can push, and asks its prompt after a yes: the server may then show the card
    // again to an account whose yes the fake door kept.
    public async ask(device: Device): Promise<boolean> {
        const res = await this.client.askPush({device: TO_WIRE[device], prompts: true})
        return res.asked
    }

    public async answer(yes: boolean, device: Device): Promise<void> {
        await this.client.answerPush({yes, device: TO_WIRE[device]})
    }

    public async permit(granted: boolean, device: Device): Promise<void> {
        await this.client.answerPermission({granted, device: TO_WIRE[device]})
    }
}
