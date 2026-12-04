package main

type Item struct {
	Value string
	Count int
}

type MaxPQ []*Item

func (pq MaxPQ) Len() int           { return len(pq) }
func (pq MaxPQ) Less(x, y int) bool { return pq[x].Count > pq[y].Count }
func (pq MaxPQ) Swap(x, y int)      { pq[x], pq[y] = pq[y], pq[x] }

func (pq *MaxPQ) Push(x any) {
	item := x.(*Item)
	*pq = append(*pq, item)
}

func (pq *MaxPQ) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil // don't stop the GC from reclaiming the item eventually
	*pq = old[0 : n-1]
	return item
}

type MinPQ []*Item

func (pq MinPQ) Len() int           { return len(pq) }
func (pq MinPQ) Less(x, y int) bool { return pq[x].Count < pq[y].Count }

func (pq MinPQ) Swap(x, y int) {
	pq[x], pq[y] = pq[y], pq[x]
}

func (pq *MinPQ) Push(x any) {
	item := x.(*Item)
	*pq = append(*pq, item)
}

func (pq *MinPQ) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil // don't stop the GC from reclaiming the item eventually
	*pq = old[0 : n-1]
	return item
}
