//go:build testing

package missions

// Every kind, one per Order type.
func TestingKinds() []Kind {
	return []Kind{
		KindTakeFor, KindTakeFrom, KindTakeIn, KindTakeFromIn, KindCatchBoxes, KindAnswerQuizzes, KindBombIn,
		KindShieldTiles, KindFortifyTiles,
	}
}

// The kind of an order, as the store keeps it.
func MissionOrderKind(order Order) Kind {
	return order.kind()
}

// The goal of an order.
func MissionOrderGoal(order Order) uint32 {
	return order.goal()
}
