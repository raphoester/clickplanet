// Evaluated by the existing mobile runner against the actual offline HTML.
;(async () => {
    const id = key => document.getElementById(key)
    const assert = (ok, msg) => {
        if (!ok) throw new Error(msg)
    }
    const until = async predicate => {
        const deadline = performance.now() + 7000
        while (!predicate() && performance.now() < deadline) await new Promise(resolve => setTimeout(resolve, 40))
        assert(predicate(), "timeout, status " + id("status").textContent + " " + id("start").textContent)
    }
    await until(() => id("start").hidden)
    assert(
        !performance.getEntriesByType("resource").some(r => /^https?:/.test(r.name)),
        "offline game requested a network asset"
    )
    const canvas = id("world")
    const cx = innerWidth / 2,
        cy = innerHeight / 2 - Math.min(innerHeight * 0.027, 20)
    const kind = innerWidth < 600 ? "touch" : "mouse"
    const fire = (type, x, y, ptr = 1, pointerType = kind) =>
        canvas.dispatchEvent(
            new PointerEvent("pointer" + type, {
                pointerType,
                pointerId: ptr,
                isPrimary: ptr === 1,
                clientX: x,
                clientY: y,
                bubbles: true,
                cancelable: true,
                button: 0,
            })
        )
    // Browser-generated pointer sequences capture automatically. Synthetic ones have no active pointer.
    canvas.setPointerCapture = () => {}
    const tap = (x, y) => {
        fire("down", x, y)
        fire("up", x, y)
    }
    const find = (label = "") => {
        for (let r = 0; r < Math.min(innerWidth, innerHeight) * 0.49; r += 9) {
            for (let i = 0; i < 24; i++) {
                let x = cx + Math.cos((i * Math.PI) / 12) * r,
                    y = cy + Math.sin((i * Math.PI) / 12) * r
                fire("move", x, y, 1, "mouse")
                if (canvas.classList.contains("aim") && id("callout").textContent.includes(label)) return [x, y]
            }
        }
        throw new Error("No cell in reach " + id("status").textContent)
    }
    const report = []
    assert(!id("hold").hidden, "not paused")
    const first = find()
    tap(...first)
    assert(id("amount").textContent === "60", "paid while paused")
    id("resume").click()
    fire("move", cx, cy, 1, "mouse")
    assert(id("callout").textContent === "Énergie 1/36 · Protégé", "one energy in the protected heart")
    tap(cx, cy)
    assert(id("amount").textContent === "60", "damaged hidden heart")
    fire("down", ...first)
    fire("move", first[0] + 22, first[1])
    fire("up", first[0] + 22, first[1])
    fire("down", ...first)
    fire("down", cx + 56, cy + 56, 2)
    fire("move", cx + 118, cy + 96, 2)
    fire("up", cx + 118, cy + 96, 2)
    fire("up", ...first)
    assert(id("amount").textContent === "60", "charged pan or zoom")
    id("center").click()
    const tile = find()
    tap(...tile)
    tap(...tile)
    assert(id("amount").textContent === "58" && id("saved").textContent === "0", "armour failed")
    tap(...tile)
    tap(...tile)
    assert(id("amount").textContent === "57" && id("saved").textContent === "1", "liberation duplicated")
    report.push("pause, protected heart, pan, pinch, armour, return")
    id("lab").click()
    id("others").value = 24
    id("others").dispatchEvent(new Event("input", {bubbles: true}))
    id("settings").querySelector(".dismiss").click()
    id("restart").click()
    id("lab").click()
    assert(id("others").value === "0" && id("amount").textContent === "60", "cancelled settings leaked into restart")
    id("others").value = 0
    id("apply").click()
    const started = performance.now()
    let finishedHeart = false
    for (let i = 0; i < 20 && !id("won").open; i++) {
        const point = find()
        if (id("callout").textContent === "Énergie 1/36 · Exposé") {
            const balance = Number(id("amount").textContent)
            tap(...point)
            assert(id("status").textContent.startsWith("0 cœur"), "the last energy point must kill the heart")
            assert(Number(id("amount").textContent) === balance - 1, "charged extra for the final hit")
            finishedHeart = true
            break
        }
        for (let j = 0; j < 3; j++) tap(...point)
    }
    const spent = 60 - Number(id("amount").textContent)
    assert(finishedHeart && spent >= 19 && spent <= 57, "cost to clear first heart")
    await until(() => id("won").open)
    report.push(
        "defeated heart after " +
            spent +
            " accepted strikes, victory in " +
            (performance.now() - started).toFixed(0) +
            " ms"
    )
    id("againGame").click()
    assert(!id("won").open && id("saved").textContent === "0" && id("amount").textContent === "60", "replay")
    for (const [mode, hearts] of [
        ["artery", 2],
        ["embryo", 1],
        ["campaign", 3],
    ]) {
        id("lab").click()
        document.querySelector('[data-mode="' + mode + '"]').click()
        assert(id("others").value === "12", "group missing in " + mode)
        id("tactics").value = "mixed"
        id("speed").value = 2
        id("pattern").value = mode === "artery" ? "rally" : mode === "embryo" ? "sessions" : "steady"
        id("apply").click()
        assert(id("status").textContent.startsWith(hearts + " cœur"), "wrong scenario " + mode)
        if (mode === "embryo") assert(id("guide").textContent.includes("46 %"), "no embryo")
        await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(r)))
    }
    id("lab").click()
    assert(
        id("others").value === "12" && id("speed").value === "2" && id("losses").children.length > 0,
        "controls/ranking"
    )
    assert(id("settings").scrollWidth <= id("settings").clientWidth, "settings too wide")
    const bounds = id("apply").getBoundingClientRect()
    assert(bounds.top > 0 && bounds.bottom < innerHeight, "apply button out of view")
    assert(!id("opening").hidden, "no campaign opening control")
    id("hearts").value = 6
    id("apply").click()
    assert(id("status").textContent.startsWith("6 cœurs"), "opening did not change")
    window.dispatchEvent(new KeyboardEvent("keydown", {code: "Space"}))
    assert(!id("hold").hidden, "Space to pause")
    window.dispatchEvent(new KeyboardEvent("keydown", {code: "Space"}))
    assert(id("hold").hidden, "Space to resume")
    report.push("restart, scenarios, profiles, active players, 2x, territory, space")
    id("lab").click()
    document.querySelector('[data-mode="outbreak"]').click()
    id("others").value = 0
    id("speed").value = "10"
    id("apply").click()
    assert(id("status").textContent === "1 cœur · 1 case" && !id("desk").hidden, "single outbreak")
    tap(cx, cy)
    assert(id("amount").textContent === "60", "paid during the wave")
    id("desk").click()
    id("strengthen").click()
    id("automatic").click()
    id("contain").click()
    assert(id("normal").textContent === "125 %" && id("automatic").textContent === "Manuel", "live settings")
    assert(id("contain").getAttribute("aria-pressed") === "true", "containment")
    id("maximum").click()
    assert(id("normal").textContent === "300 %", "max power")
    assert(id("panel").scrollWidth <= id("panel").clientWidth, "desk too wide")
    await until(() => id("status").textContent === "12 cœurs · 800 cases")
    id("clock").click()
    assert(!id("hold").hidden && id("land").textContent === "800 cases", "combat didn't open")
    assert(!id("allowance").hidden && id("allowance").textContent === "Marge +0", "containment allows growth")
    id("contain").click()
    assert(id("allowance").textContent === "Marge +60", "rolling allowance missing")
    id("contain").click()
    id("normal").click()
    assert(id("normal").textContent === "100 %" && !id("hold").hidden, "tune resumed a pause")
    id("resume").click()
    id("center").click()
    const edge = find()
    for (let i = 0; i < 3; i++) tap(...edge)
    assert(
        id("saved").textContent === "1" && id("land").textContent === "799 cases",
        "must be able to strike under containment"
    )
    id("stop").click()
    id("cancel-stop").click()
    assert(!id("won").open && id("really-stop").hidden, "cancel should keep the match")
    id("stop").click()
    id("release").click()
    assert(id("won").open && id("outcome").textContent === "Invasion interrompue", "stop announced a win")
    id("againGame").click()
    assert(id("status").textContent === "1 cœur · 1 case", "operator can restart")
    report.push("eruption, live controls, containment, combat, stop")
    if (!id("panel").hidden) id("hide-panel").click()
    id("lab").click()
    document.querySelector('[data-mode="channel"]').click()
    id("others").value = 12
    id("effort").value = 0
    id("pattern").value = "steady"
    id("speed").value = 2
    id("apply").click()
    assert(!id("coast").hidden && id("phase").textContent === "24 filaments en mer", "no Channel departure")
    // Keep the crossing at the former maximum, with a single volley in flight.
    id("desk").click()
    id("weaken").click()
    assert(id("normal").textContent === "75 %", "Channel power")
    id("hide-panel").click()
    id("center").click()
    id("in").click()
    id("coast").click()
    await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))
    const shore = find("Ancrage · France")
    for (let i = 0; i < 3; i++) tap(...shore)
    assert(id("saved").textContent === "1" && id("phase").textContent === "23 filaments en mer", "single interception")
    await until(() => id("phase").textContent === "23 filaments actifs")
    const opposite = find("Ancrage · Royaume-Uni")
    for (let i = 0; i < 3; i++) tap(...opposite)
    assert(id("saved").textContent === "2" && id("phase").textContent === "22 filaments actifs", "cut from England")
    report.push("crossing, recenter, interception, opposite shore")
    return [kind, innerWidth, innerHeight, ...report]
})()
