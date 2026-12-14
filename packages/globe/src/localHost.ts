const NAMES = ["localhost", "0.0.0.0", "[::1]", "[::]"]
const PRIVATE_IPV4 = /^(127\.\d{1,3}|10\.\d{1,3}|192\.168|172\.(1[6-9]|2\d|3[01]))\.\d{1,3}\.\d{1,3}$/

export function isLocalHost(hostname: string): boolean {
    const host = hostname.toLowerCase()
    return NAMES.includes(host) || host.endsWith(".localhost") || host.endsWith(".local") || PRIVATE_IPV4.test(host)
}
