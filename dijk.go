package main

import "container/heap"

type dijkNode struct {
	key  string
	cost int
	idx  int // heap index
}

type dijkHeap []*dijkNode

func (h dijkHeap) Len() int            { return len(h) }
func (h dijkHeap) Less(i, j int) bool  { return h[i].cost < h[j].cost }
func (h dijkHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i]; h[i].idx = i; h[j].idx = j }
func (h *dijkHeap) Push(x interface{}) { n := x.(*dijkNode); n.idx = len(*h); *h = append(*h, n) }
func (h *dijkHeap) Pop() interface{} {
	old := *h
	n := old[len(old)-1]
	*h = old[:len(old)-1]
	return n
}

type nodeRecord struct {
	cost    int
	prevKey string
	move    Direction
	isStart bool
}

type DijkResult struct {
	costs     map[string]nodeRecord
	states    map[string]State
	targetKey string
	found     bool
}

func Dijk(start State, neighbors func(State, func(Direction, State)), stop func(State) bool) DijkResult {
	startKey := start.Key()

	costs := map[string]nodeRecord{
		startKey: {cost: 0, isStart: true},
	}
	states := map[string]State{
		startKey: start,
	}

	pq := &dijkHeap{}
	heap.Init(pq)
	heap.Push(pq, &dijkNode{key: startKey, cost: 0})

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*dijkNode)
		curKey := cur.key
		curCost := cur.cost

		// skip stale entries
		if rec, ok := costs[curKey]; !ok || curCost > rec.cost {
			continue
		}

		curState := states[curKey]

		if stop(curState) {
			return DijkResult{costs: costs, states: states, targetKey: curKey, found: true}
		}

		neighbors(curState, func(d Direction, next State) {
			nextKey := next.Key()
			newCost := curCost + 1
			if rec, ok := costs[nextKey]; !ok || newCost < rec.cost {
				costs[nextKey] = nodeRecord{cost: newCost, prevKey: curKey, move: d}
				states[nextKey] = next
				heap.Push(pq, &dijkNode{key: nextKey, cost: newCost})
			}
		})
	}

	return DijkResult{costs: costs, states: states, found: false}
}

func Recon(res DijkResult) ([]State, []Direction, int) {
	if !res.found {
		return nil, nil, 0
	}
	// walk back from target to start
	var revStates []State
	var revDirs []Direction

	key := res.targetKey
	for {
		rec := res.costs[key]
		revStates = append(revStates, res.states[key])
		if rec.isStart {
			break
		}
		revDirs = append(revDirs, rec.move)
		key = rec.prevKey
	}

	n := len(revStates)
	states := make([]State, n)
	for i, s := range revStates {
		states[n-1-i] = s
	}
	m := len(revDirs)
	dirs := make([]Direction, m)
	for i, d := range revDirs {
		dirs[m-1-i] = d
	}

	cost := res.costs[res.targetKey].cost
	return states, dirs, cost
}
