package organism

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cpcolls"
)

// A flat axial hex fixture. Reserve tile zero for the absence of a tile.
type field struct {
	passages []Passage
	links    map[uint32][]uint32
	blocked  *cpcolls.Set[uint32]
}

func at(q, r int) uint32 { return uint32(2001 + q + 60*r) }

func hexes() *field {
	f := &field{links: map[uint32][]uint32{}, blocked: cpcolls.NewSet[uint32]()}
	for q := -18; q <= 18; q++ {
		for r := -18; r <= 18; r++ {
			for _, offset := range [][2]int{{1, 0}, {0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}} {
				a, b := q+offset[0], r+offset[1]
				if a >= -18 && a <= 18 && b >= -18 && b <= 18 {
					f.links[at(q, r)] = append(f.links[at(q, r)], at(a, b))
				}
			}
		}
	}
	return f
}

func (f *field) Passages() []Passage           { return f.passages }
func (f *field) Neighbours(id uint32) []uint32 { return f.links[id] }
func (f *field) Site(id uint32) Site {
	if f.blocked.Contains(id) || f.links[id] == nil {
		return Protected
	}
	return Settled
}

func launch(t *testing.T, seeds ...uint32) *Invasion {
	t.Helper()
	v, err := Start(hexes(), DefaultRules(), seeds...)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func cut(t *testing.T, v *Invasion, id uint32) {
	t.Helper()
	hp := v.Tissue(id).HP
	for k := 1; k <= hp; k++ {
		r := v.Strike(id)
		if !r.Hit || r.Liberated != (k == hp) {
			t.Fatalf("tile %d, hit %d/%d: %+v", id, k, hp, r)
		}
	}
}

func TestLaunchAndActivity(t *testing.T) {
	f := hexes()
	f.blocked.Add(at(0, 0))
	for _, seeds := range [][]uint32{nil, {0}, {at(0, 0)}, {at(1, 0)}, {at(4, 4), at(4, 5)}} {
		if _, err := Start(f, DefaultRules(), seeds...); err == nil {
			t.Fatalf("accepted %v", seeds)
		}
	}
	v := launch(t, at(0, 0))
	for range 120 {
		v.Step(0)
	}
	if len(v.Cells) != 7 || v.Hearts[at(0, 0)].Reserve != 18 {
		t.Fatal("idle tabs fed the creature")
	}
	r := v.Rules
	if r.Income(0) != 0 {
		t.Fatal("activity at zero")
	}
	if math.Abs(r.Income(r.Typical)/Period.Seconds()/r.Typical-r.Share) > 1e-8 {
		t.Fatal("wrong normal rate")
	}
	if a, b := r.Income(2), r.Income(10); !(a < b && 5*a > b) {
		t.Fatal("growth is not sublinear")
	}
	if Smooth(10, 0, 20*time.Second, 20*time.Second) != 5 {
		t.Fatal("activity half-life")
	}
}

func TestMatureFrontGrowsAroundExcludedSites(t *testing.T) {
	left, right := at(-6, 0), at(6, 0)
	board := hexes()
	blocked := at(-6, 4)
	board.blocked.Add(blocked)
	one, err := StartMature(board, DefaultRules(), left, right)
	if err != nil {
		t.Fatal(err)
	}
	two, err := StartMature(board, DefaultRules(), right, left)
	if err != nil || !reflect.DeepEqual(one, two) {
		t.Fatal("changing the order of the launch moved the boundary", err)
	}
	if one.Cells[blocked] != nil || one.Cells[at(0, 0)].Source != left {
		t.Fatal("ignored a protected site or the nearest-heart tie break")
	}
	for _, root := range []uint32{left, right} {
		if !one.Hearts[root].Mature || one.Hearts[root].Reserve != matureReserve {
			t.Fatal("wrong opening reserve")
		}
		core := 0
		for _, c := range one.Cells {
			if c.Core == root {
				core++
			}
		}
		if core != 19 {
			t.Fatalf("expected a full core, got %d cells", core)
		}
	}
	board.blocked.Add(at(6, 2))
	if v, err := StartMature(board, DefaultRules(), left, right); v != nil || !errors.Is(err, ErrMatureSite) {
		t.Fatal("published part of an opening with a blocked core", err)
	}
}

func TestSealedHeartUsesOnlyEnergy(t *testing.T) {
	for _, mature := range []bool{false, true} {
		root := at(0, 0)
		v := launch(t, root)
		h := v.Hearts[root]
		h.Mature, h.Reserve = mature, 12
		if v.Cells[root].HP != 0 || v.Tissue(root).Open || v.Strike(root).Hit {
			t.Fatal("the covered centre must have no ordinary HP and reject direct hits")
		}
		for left := 12; left > 0; left-- {
			if got := v.Tissue(root); got.HP != left || got.Capacity != h.Capacity() {
				t.Fatalf("wrong energy reading: %+v", got)
			}
			if hit := v.Enclose(root); !hit.Hit || hit.Killed != (left == 1) || hit.Liberated != hit.Killed {
				t.Fatalf("wrong result with %d energy: %+v", left, hit)
			}
		}
		if v.Hearts[root] != nil || v.Cells[root] != nil || v.Enclose(root).Hit {
			t.Fatal("empty heart still occupied the tile")
		}
		if got := v.Tissue(at(1, 0)); got.HP != Armor || got.Capacity != 0 {
			t.Fatal("heart damage affected a neighbouring shield")
		}
	}
}

func TestShieldHealingCostsTimeAndReserve(t *testing.T) {
	root, id := at(0, 0), at(1, 0)
	v := launch(t, root)
	if v.Strike(root).Hit || v.Strike(0).Hit {
		t.Fatal("could hit a buried or absent cell")
	}
	v.Hearts[root].Reserve = 8
	if got := v.Strike(id); !got.Hit || got.Liberated {
		t.Fatal(got)
	}
	v.Step(1)
	if v.Cells[id].HP != 2 {
		t.Fatal("healed before one full beat")
	}
	v.Step(0)
	if v.Cells[id].HP != 3 || v.Hearts[root].Reserve != 7 {
		t.Fatal("heal was missing or free")
	}
	v.Hearts[root].Reserve = 1
	v.Strike(id)
	v.Step(0)
	v.Step(0)
	if v.Cells[id].HP != 2 || v.Hearts[root].Reserve != 1 {
		t.Fatal("repair spent the heart's last energy")
	}
}

type drainingGround struct{ *field }

func (g drainingGround) CombatSite(id uint32) Site { return g.Site(id) }
func (drainingGround) Intercept(_ uint32, reserve int) (bool, int) {
	return true, reserve
}

func TestRepairSparesTheLastEnergyButATrapCanTakeIt(t *testing.T) {
	root, lobe := at(0, 0), at(1, 0)
	v := launch(t, root)
	h := v.Hearts[root]
	cut(t, v, lobe)
	v.Beat += 2
	h.Reserve = Armor
	if !v.closeBreach(h) || h.Reserve != Armor || v.Cells[lobe] != nil {
		t.Fatal("repair would have cost the heart its life")
	}
	h.Reserve++
	v.ground = drainingGround{hexes()}
	if !v.closeBreach(h) || v.Hearts[root] != nil || h.Reserve != 0 || v.Cells[root] != nil || v.Cells[lobe] != nil {
		t.Fatal("trap did not kill a heart that paid for a repair")
	}
	v.Step(100)
	if len(v.Cells) != 0 {
		t.Fatal("dead heart recovered on the next beat")
	}
}

func TestBreachCanBeRushedOrRepaired(t *testing.T) {
	root, tile := at(0, 0), at(1, 0)
	v := launch(t, root)
	v.Hearts[root].Reserve = 8
	cut(t, v, tile)
	v.Step(3)
	if v.Cells[tile] != nil {
		t.Fatal("no opening after a cut")
	}
	v.Step(0)
	if v.Cells[tile] == nil || v.Cells[tile].HP != Armor || v.Hearts[root].Reserve != 5 {
		t.Fatal("the heart left its own lobe open or repaired for free")
	}
	for _, id := range v.ground.Neighbours(root) {
		cut(t, v, id)
	}
	if !v.Exposed(root) {
		t.Fatal("could not finish the exposed centre")
	}
	for range v.Hearts[root].Reserve - 1 {
		v.Strike(root)
	}
	if got := v.Strike(root); !got.Killed || !got.Liberated {
		t.Fatal(got)
	}
	for range 60 {
		v.Step(30)
	}
	if len(v.Hearts)+len(v.Cells) != 0 {
		t.Fatal("manual invasion restarted itself")
	}
}

func TestOrphanReconnectsDirectlyWithPaidArmor(t *testing.T) {
	root := at(0, 0)
	v := launch(t, root)
	for q := 6; q <= 8; q++ {
		v.Cells[at(q, 0)] = &Cell{HP: Armor, Source: root}
	}
	v.Hearts[root].Reserve = 24
	v.Step(0)
	if v.Cells[at(2, 0)] == nil || v.Cells[at(5, 0)] == nil {
		t.Fatal("both ends must contribute on the shortest route")
	}
	for _, id := range []uint32{at(2, 0), at(5, 0)} {
		if v.Cells[id].HP != Armor {
			t.Fatal("single-click strand")
		}
	}
	if len(v.Cells) != 13 {
		t.Fatalf("regrew %d cells in one beat", len(v.Cells)-10)
	}
	bank := v.Hearts[root].Reserve
	for _, c := range v.Cells {
		bank += c.Sap
	}
	if bank != 24-3*Armor {
		t.Fatal("stranded energy was minted or double charged", bank)
	}
	v.Step(0)
	v.Step(0)
	if v.Cells[at(7, 0)].Isolated != 0 || v.Cells[at(7, 0)].Source != root {
		t.Fatal("rejoined tissue not supplied")
	}
}

func TestBlockedGapAndHeartlessTissue(t *testing.T) {
	root, tip := at(0, 0), at(4, 0)
	v := launch(t, root)
	v.Cells[tip] = &Cell{Source: root, HP: Armor}
	for r := -18; r <= 18; r++ {
		v.ground.(*field).blocked.Add(at(2, r))
	}
	v.Step(0)
	if v.Cells[tip].Isolated == 0 {
		t.Fatal("protected gap crossed")
	}
	before := v.Hearts[root].Reserve
	for range Necrosis {
		v.Step(0)
	}
	if v.Cells[tip] != nil || v.Hearts[root].Reserve != before {
		t.Fatal("a dying fragment drained its former heart repeatedly")
	}
}

func TestSupplyRequiresContinuousLivingStrands(t *testing.T) {
	a, b := at(-3, 0), at(3, 0)
	for lanes := 0; lanes <= 3; lanes++ {
		v := launch(t, a, b)
		for _, row := range []int{0, -1, 1}[:lanes] {
			for q := -3; q <= 3; q++ {
				if v.Cells[at(q, row)] == nil {
					v.Cells[at(q, row)] = &Cell{HP: Armor}
				}
			}
		}
		v.Hearts[a].Reserve = 1
		v.Hearts[a].Wounded = 0
		v.Hearts[b].Reserve = 27
		v.Step(0)
		if v.Hearts[a].Reserve != 1+2*lanes || v.Hearts[b].Reserve != 27-2*lanes {
			t.Fatalf("%d lanes, reserves %d %d", lanes, v.Hearts[a].Reserve, v.Hearts[b].Reserve)
		}
		for _, tr := range v.Transfers {
			if tr.Path[0] != b || tr.Path[len(tr.Path)-1] != a {
				t.Fatal("supply reversed")
			}
			for i, id := range tr.Path {
				if v.Cells[id] == nil || (i > 0 && !slices.Contains(v.ground.Neighbours(id), tr.Path[i-1])) {
					t.Fatal("teleported through a gap")
				}
			}
		}
		if len(v.Hearts) != 2 {
			t.Fatal("two independent hearts must survive")
		}
	}
}

func TestDetachedEmbryoCanFinish(t *testing.T) {
	v := launch(t, at(0, 0))
	bud := at(12, 0)
	v.Cells[bud] = &Cell{Investment: Gestation - 2, HP: Armor, Source: at(0, 0)}
	v.Step(0)
	if v.Hearts[bud] == nil || v.Cells[bud].Core != bud {
		t.Fatal("lost a viable late embryo")
	}
	if v.Hearts[at(0, 0)].Reserve != 15 {
		t.Fatal("bad cost for the sap left in the fragment")
	}
}

func TestViableBudCommitsSapOverSeveralBeats(t *testing.T) {
	root, bud := at(0, 0), at(8, 0)
	v := launch(t, root)
	for q := 7; q <= 9; q++ {
		v.Cells[at(q, 0)] = &Cell{HP: Armor, Source: root}
	}
	v.Hearts[root].Reserve = 30
	v.Cells[bud].Investment = Gestation - 9
	for remaining := 6; remaining >= 0; remaining -= 3 {
		v.Step(0)
		if len(v.Cells) != 10 || v.Hearts[root].Reserve != 21 {
			t.Fatal("regrowing a bridge consumed the embryo's budget")
		}
		if remaining > 0 && v.Cells[bud].Investment != Gestation-remaining {
			t.Fatalf("gestation %d, want %d", v.Cells[bud].Investment, Gestation-remaining)
		}
	}
	if v.Hearts[bud] == nil || v.Cells[bud].Core != bud {
		t.Fatal("no birth after three beats")
	}
}

func TestNoLastHeartResurrection(t *testing.T) {
	root, bud := at(0, 0), at(6, 0)
	for _, viable := range []bool{false, true} {
		v := launch(t, root)
		v.Cells[bud] = &Cell{HP: Armor, Source: root, Investment: Gestation - 1}
		if viable {
			v.Cells[bud].Sap = 1
		}
		for _, id := range v.ground.Neighbours(root) {
			cut(t, v, id)
		}
		cut(t, v, root)
		v.Step(100)
		if viable != (v.Hearts[bud] != nil) || viable != (len(v.Cells) == 1) {
			t.Fatalf("extinction or last birth failed, viable=%t", viable)
		}
	}
}

func TestIdleStopsTheFront(t *testing.T) {
	v := launch(t, at(0, 0))
	for range 24 {
		v.Step(9)
	}
	for range 4 {
		v.Step(0)
	}
	size := len(v.Cells)
	for range 40 {
		v.Step(0)
	}
	if size <= 7 || len(v.Cells) != size || v.Power != 0 {
		t.Fatalf("idle growth %d to %d at %.2f/s", size, len(v.Cells), v.Power)
	}
}

// Damage, a lost reserve or a birth may consume energy. Movement, repair,
// isolation and reconnection must never manufacture it, even when the
// organism has filled all reachable land.
func TestGlobalBudgetSurvivesRepeatedCuts(t *testing.T) {
	rules := DefaultRules()
	board := hexes()
	for q := -18; q <= 18; q++ {
		for r := -18; r <= 18; r++ {
			if q < -12 || q > 12 || r < -8 || r > 8 {
				board.blocked.Add(at(q, r))
			}
		}
	}
	land := len(board.links) - board.blocked.Len()
	v, err := StartMature(board, rules, at(-6, 0), at(6, 0))
	if err != nil {
		t.Fatal(err)
	}
	stored := func() float64 {
		total := 0.0
		for id, c := range v.Cells {
			if (c.HP == 0) != (v.Hearts[id] != nil) || c.HP < 0 || c.HP > Armor || c.Sap < 0 || c.Investment < 0 || c.Investment >= Gestation {
				t.Fatalf("invalid tissue at beat %d: %+v", v.Beat, c)
			}
			total += float64(c.HP + c.Sap + c.Investment)
		}
		for id, h := range v.Hearts {
			if c := v.Cells[id]; c == nil || c.Core != id || h.Reserve < 1 || h.Reserve > h.Capacity() || h.Credit < 0 || h.Credit >= 1 {
				t.Fatalf("invalid heart at beat %d: %+v", v.Beat, h)
			}
			total += float64(h.Reserve) + h.Credit
		}
		return total
	}
	filled := false
	for tick := range 660 {
		before := stored()
		hits := 0
		if tick >= 280 && tick%8 < 6 {
			front := v.Front()
			if len(front) == 0 {
				t.Fatal("no exposed targets")
			}
			for i := range tick % 13 {
				if v.Strike(front[(tick*31+i/Armor)%len(front)]).Hit {
					hits++
				}
			}
		}
		v.Step(hits + 7)
		if spent, available := stored()+float64(hits), before+rules.Income(v.Power); spent > available+1e-7 {
			t.Fatalf("beat %d used %.3f with only %.3f available", v.Beat, spent, available)
		}
		filled = filled || len(v.Cells) == land
		if len(v.Cells) > land {
			t.Fatal("crossed the protected boundary")
		}
	}
	if !filled {
		t.Fatal("the test never filled the available land")
	}
}

func TestNaturalBirthAndStableSimulation(t *testing.T) {
	a, b := launch(t, at(0, 0)), launch(t, at(0, 0))
	// Starting from seven cells, a sustained 8 clicks per beat must
	// support a second heart within five minutes. It must pay all 30
	// units, with the original heart retaining its emergency reserve.
	started := 0
	for range 5 * time.Minute / Period {
		a.Step(8)
		b.Step(8)
		if len(a.Hearts) > 1 {
			break
		}
		for _, c := range a.Cells {
			if c.Investment == 0 || started != 0 {
				continue
			}
			started = a.Beat
			if len(a.Cells) < nurserySize || c.Investment != 1 || a.Hearts[at(0, 0)].Reserve < matureReserve {
				t.Fatal("immature, unpaid or premature gestation")
			}
		}
	}
	if len(a.Hearts) != 2 || started == 0 || a.Beat-started < Gestation/2 {
		t.Fatalf("gestation started at %d, %d hearts at beat %d", started, len(a.Hearts), a.Beat)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("simulations diverged on equal input")
	}
	if !a.Hearts[at(0, 0)].Mature {
		t.Fatal("failed to mature")
	}
}

func TestSlowFrontCanAffordAGestation(t *testing.T) {
	v := launch(t, at(0, 0))
	for range 1280 {
		v.Step(1)
	}
	if len(v.Hearts) < 2 {
		t.Fatal("slow income always went to growth before gestation")
	}
}

func TestExposedHeartsDieOnTheLastEnergyPoint(t *testing.T) {
	for _, mature := range []bool{false, true} {
		for _, energy := range []int{1, 2, 6, 18} {
			root := at(0, 0)
			v := launch(t, root)
			h := v.Hearts[root]
			h.Mature, h.Reserve = mature, energy
			for _, near := range v.ground.Neighbours(root) {
				cut(t, v, near)
			}
			for left := energy; left > 0; left-- {
				if v.Tissue(root).HP != left {
					t.Fatalf("expected %d remaining hits", left)
				}
				hit := v.Strike(root)
				if !hit.Hit || hit.Killed != (left == 1) || hit.Liberated != hit.Killed || h.Reserve != left-1 {
					t.Fatalf("mature=%v, energy=%d, impact=%+v", mature, left, hit)
				}
			}
			v.Step(100)
			if v.Cells[root] != nil || v.Hearts[root] != nil || v.Strike(root).Hit {
				t.Fatal("an exhausted heart survived to receive income")
			}
		}
	}
}

func TestTriageDoesNotAmputate(t *testing.T) {
	root, lobe, branch := at(0, 0), at(1, 0), at(2, 0)
	v := launch(t, root)
	v.Cells[branch] = &Cell{HP: Armor, Source: root}
	v.Hearts[root].Reserve = 2
	if !v.Strike(branch).Hit || !v.Strike(lobe).Hit {
		t.Fatal("fixture is buried")
	}
	v.Step(2)
	v.Step(0)
	if v.Cells[lobe].HP != Armor || v.Cells[branch].HP != Armor-1 || v.Cells[branch].Source != root || v.Cells[branch].Isolated != 0 {
		t.Fatal("expected a repaired lobe and a wounded, attached branch")
	}
}
