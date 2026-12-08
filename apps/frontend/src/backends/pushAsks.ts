export type Device = "android" | "iphone" | "desktop" | "other"

// Whether a player wants an alert on its phone when its land is attacked. No alert is sent: the answers say whether
// to build them. Auth keeps who was asked, and who said yes or no.
export interface PushAsks {
    // Whether the card may show, kept as shown when it may.
    ask(device: Device): Promise<boolean>

    answer(yes: boolean, device: Device): Promise<void>
}
