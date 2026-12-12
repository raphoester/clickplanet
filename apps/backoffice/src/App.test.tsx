// @vitest-environment jsdom
import {Code, ConnectError} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, beforeEach, expect, it, vi} from "vitest"
import {authAdmin} from "./api.ts"
import {App} from "./App.tsx"
import {CLIENTS} from "./clients.ts"
import {WhoAmIResponse} from "./gen/grpc/auth/v1/admin_pb.ts"

vi.mock("./clients.ts", async () => {
    const {FakeAdmin} = await import("./fakeAdmin.ts")
    return {CLIENTS: new FakeAdmin().clients()}
})

// A tab opened before a deploy can ask for a file the server no longer has.
vi.mock("./pages/Clips.tsx", () => { throw new Error("Missing file") })

beforeEach(() => {
    vi.stubGlobal("matchMedia", () => ({matches: true, addEventListener() {}, removeEventListener() {}}))
    vi.spyOn(authAdmin, "whoAmI").mockResolvedValue(new WhoAmIResponse({accountId: "operator"}))
})

afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    window.history.replaceState(null, "", "/")
})

it("keeps a deep link behind the operator check", async () => {
    window.history.replaceState(null, "", "#/players/203.0.113.7")
    vi.mocked(authAdmin.whoAmI).mockRejectedValueOnce(new ConnectError("refused", Code.PermissionDenied))
    const inspect = vi.spyOn(CLIENTS.antibot, "inspectPlayer")

    render(<App callback={undefined}/>)

    expect(await screen.findByText("This Google account is not an operator.")).toBeTruthy()
    expect(screen.queryByRole("navigation")).toBeNull()
    expect(inspect).not.toHaveBeenCalled()
})

it("opens a linked address and keeps navigation available across groups", async () => {
    window.history.replaceState(null, "", "#/players/2001%3Adb8%3A%3A%2F64")
    render(<App callback={undefined}/>)

    expect(await screen.findByRole("heading", {name: "2001:db8::/64"})).toBeTruthy()
    fireEvent.click(screen.getByRole("button", {name: "Reconcile titles"}))
    expect(await screen.findByRole("region", {name: "Reconcile the titles"})).toBeTruthy()
    expect(window.location.hash).toBe("#/titles")
})

it("offers a reload after a failed download and lets the operator open another page", async () => {
    window.history.replaceState(null, "", "#/lab")
    vi.spyOn(console, "error").mockImplementation(() => {})
    render(<App callback={undefined}/>)

    expect(await screen.findByRole("button", {name: "Reload"})).toBeTruthy()
    fireEvent.click(screen.getByRole("button", {name: "Download a replay"}))
    expect(screen.getByRole("region", {name: "Download a replay"})).toBeTruthy()
    expect(screen.queryByRole("alert")).toBeNull()
})

it("opens a linked commerce month after the operator check and puts the next choice in the address", async () => {
    window.history.replaceState(null, "", "#/commerce/2024-02")
    const report = vi.spyOn(CLIENTS.shop, "getCommerceReport")
    render(<App callback={undefined}/>)

    await screen.findByRole("heading", {name: "2024-02 · UTC"})
    expect(report).toHaveBeenCalledWith({month: "2024-02"}, expect.anything())
    fireEvent.change(screen.getByLabelText("Complete month (UTC)"), {target: {value: "2024-01"}})
    fireEvent.click(screen.getByRole("button", {name: "Show month"}))
    await screen.findByRole("heading", {name: "2024-01 · UTC"})
    expect(window.location.hash).toBe("#/commerce/2024-01")
})
