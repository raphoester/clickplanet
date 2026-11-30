package fronts

// Change is a change of one Front, and the parts and events it names: the store reads only those of what it counted.
type Change struct {
	parts     []Part
	positions []Position
	of        func(Front) (Front, error)
}

func (c Change) Parts() []Part {
	return c.parts
}

func (c Change) Positions() []Position {
	return c.positions
}

func (c Change) Of(front Front) (Front, error) {
	return c.of(front)
}

func Counting(taken ...Taken) Change {
	parts := make([]Part, len(taken))
	for i, told := range taken {
		parts[i] = told.Part
	}
	return Change{parts: parts, positions: []Position{}, of: func(front Front) (Front, error) {
		for _, told := range taken {
			front = front.withTaken(told)
		}
		return front, nil
	}}
}

func Forgetting(forgotten ...Forgotten) Change {
	return Change{parts: []Part{}, positions: positionsOf(forgotten), of: func(front Front) (Front, error) {
		for _, told := range forgotten {
			front = front.withForgotten(told)
		}
		return front, nil
	}}
}

// Filling is the ledger's count of the takes before below, each forgotten event of them beside.
func Filling(below Position, takes []Takes, forgotten []Forgotten) Change {
	return Change{parts: []Part{}, positions: positionsOf(forgotten), of: func(front Front) (Front, error) {
		return front.withLedger(below, takes, forgotten)
	}}
}

func positionsOf(forgotten []Forgotten) []Position {
	positions := make([]Position, len(forgotten))
	for i, told := range forgotten {
		positions[i] = told.Position
	}
	return positions
}
