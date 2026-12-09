import {Device, PushAsks} from "./pushAsks.ts"

// Asks until it is answered, on any day.
export class FakePushAsks implements PushAsks {
    public readonly answers: {yes: boolean, device: Device}[] = []
    public readonly permissions: {granted: boolean, device: Device}[] = []

    public async ask(): Promise<boolean> {
        return this.answers.length === 0
    }

    public async answer(yes: boolean, device: Device): Promise<void> {
        this.answers.push({yes, device})
    }

    public async permit(granted: boolean, device: Device): Promise<void> {
        this.permissions.push({granted, device})
    }
}
