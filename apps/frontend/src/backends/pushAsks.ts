export type Device = "android" | "iphone" | "desktop" | "other"

// Whether a player wants an alert in its browser when its land is attacked. Auth keeps who was asked, who said yes or
// no, and what the browser's own prompt answered after a yes.
export interface PushAsks {
    // Whether the card may show, kept as shown when it may.
    ask(device: Device): Promise<boolean>

    answer(yes: boolean, device: Device): Promise<void>

    // The browser's prompt, after a yes: refused when the last answer is no yes, or this one was told already.
    permit(granted: boolean, device: Device): Promise<void>
}
