package utils

import (
	"container/heap"
	"errors"
)

var AStarNotFound = errors.New("astar: unable to find final state")

type HeuristicGraph[T comparable] interface {
	Graph[T]
	Heuristic(T) int
}

type AStarItem[T comparable] struct {
	State T
	G     int
	F     int
}

type AStarQueue[T comparable] []AStarItem[T]

func (q AStarQueue[T]) Len() int {
	return len(q)
}

func (q AStarQueue[T]) Less(i, j int) bool {
	if q[i].F == q[j].F {
		// Prefer states closer to the goal when F is equal.
		return q[i].G > q[j].G
	}

	return q[i].F < q[j].F
}

func (q AStarQueue[T]) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
}

func (q *AStarQueue[T]) Push(x any) {
	*q = append(*q, x.(AStarItem[T]))
}

func (q *AStarQueue[T]) Pop() any {
	old := *q
	n := len(old)
	item := old[n-1]

	// Release references held by the removed item.
	old[n-1] = AStarItem[T]{}
	*q = old[:n-1]

	return item
}

type AStar[T comparable] struct {
	Queue    AStarQueue[T]
	Distance map[T]int
}

func NewAStar[T comparable]() *AStar[T] {
	return &AStar[T]{
		Queue:    make(AStarQueue[T], 0),
		Distance: make(map[T]int),
	}
}

func (a *AStar[T]) Run(g HeuristicGraph[T]) (T, error) {
	start := g.GetInitial()

	// Reset search state so the instance can be reused.
	a.Queue = a.Queue[:0]
	clear(a.Distance)

	heap.Init(&a.Queue)

	a.Distance[start] = 0

	heap.Push(&a.Queue, AStarItem[T]{
		State: start,
		G:     0,
		F:     g.Heuristic(start),
	})

	for a.Queue.Len() > 0 {
		item := heap.Pop(&a.Queue).(AStarItem[T])
		s := item.State

		// Ignore outdated priority queue entries.
		if item.G != a.Distance[s] {
			continue
		}

		if g.IsFinal(s) {
			return s, nil
		}

		for _, ns := range g.GetNeighbors(s) {
			newG := item.G + 1

			oldG, exists := a.Distance[ns]

			if exists && newG >= oldG {
				continue
			}

			a.Distance[ns] = newG

			heap.Push(&a.Queue, AStarItem[T]{
				State: ns,
				G:     newG,
				F:     newG + g.Heuristic(ns),
			})
		}
	}

	return start, AStarNotFound
}
