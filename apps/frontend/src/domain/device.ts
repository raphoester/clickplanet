import type {Device} from "../backends/pushAsks.ts"

// An iPad says it is a Mac, with touch.
export function deviceOf(userAgent: string, touchPoints: number): Device {
    if (/Android/i.test(userAgent)) return "android"
    if (/iPhone|iPod/.test(userAgent)) return "iphone"
    if (/iPad|Mobi|Tablet/i.test(userAgent) || (/Macintosh/.test(userAgent) && touchPoints > 1)) return "other"
    return "desktop"
}
