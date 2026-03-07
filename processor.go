package main

import (
	"fmt"
	"sort"
	"strings"
)

// BFS finds the shortest path between start and end rooms using Breadth-First Search algorithm
func BFS(start, end *Room) []*Room {
	queue := [][]*Room{{start}}
	visited := map[string]bool{start.Name: true}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		last := path[len(path)-1]

		if last == end {
			return path
		}

		for _, neighbor := range last.Links {
			if !visited[neighbor.Name] && !neighbor.Blocked {
				visited[neighbor.Name] = true
				newPath := append([]*Room{}, path...)
				newPath = append(newPath, neighbor)
				queue = append(queue, newPath)
			}
		}
	}
	return nil
}

// FindAllPaths will "draw" the rooms and corridors of the colony and find all the paths from
// start to end using BFS. It will also mark the rooms as blocked
// to avoid finding the same path multiple times.
func FindAllPaths(colony *Colony) [][]*Room {
	var paths [][]*Room

	for {
		path := BFS(colony.Start, colony.End)
		if path == nil {
			break
		}

		paths = append(paths, path)

		for _, room := range path {
			if !room.IsStart && !room.IsEnd {
				room.Blocked = true
			}
		}
	}

	return paths

}

// DistributeAnts distribute the ants through the different paths to avoid blockages and minimize the total time to move all ants from start to end.
// It returns a slice of Path structs, each containing a path and the number of ants assigned to it.
func DistributeAnts(colony *Colony, paths [][]*Room) []*Path {
	var result []*Path

	for _, p := range paths {
		path := &Path{
			Rooms:     p,
			Positions: make([]int, len(p)),
		}
		result = append(result, path)
	}

	for i := 0; i < len(colony.Ants); i++ {
		best := result[0]
		for _, p := range result {
			if len(p.Rooms)+p.AntsAssigned < len(best.Rooms)+best.AntsAssigned {
				best = p
			}
		}
		best.AntsAssigned++
	}

	return result
}

// MoveAntsMulti is pretty simple, it moves the ants through the paths assigned to them by DistributeAnts.
// It moves the ants in a way that avoids blockages and minimizes the total time to move all ants from start to end.
// It prints the moves of the ants in the required format.
func MoveAntsMulti(colony *Colony, paths []*Path) {

	totalAnts := len(colony.Ants)
	finished := 0
	nextAntID := 1

	for finished < totalAnts {

		//var moves []string
		moveMap := make(map[int]string)

		for _, path := range paths {

			// Move ants forward (backward loop)
			for i := len(path.Rooms) - 1; i > 0; i-- {

				// If current position has ant
				if path.Positions[i-1] != 0 {

					// If next room is empty
					if path.Positions[i] == 0 {

						antID := path.Positions[i-1]
						path.Positions[i] = antID
						path.Positions[i-1] = 0

						// moves = append(moves,
						// 	fmt.Sprintf("L%d-%s",
						// 		antID,
						// 		path.Rooms[i].Name))
						moveMap[antID] = fmt.Sprintf("L%d-%s", antID, path.Rooms[i].Name)

						// If reached end
						if path.Rooms[i].IsEnd {
							finished++
							path.Positions[i] = 0
						}
					}
				}
			}

			// Add new ant from start
			if nextAntID <= totalAnts &&
				path.AntsAssigned > 0 &&
				path.Positions[1] == 0 {

				path.Positions[1] = nextAntID

				// moves = append(moves,
				// 	fmt.Sprintf("L%d-%s",
				// 		nextAntID,
				// 		path.Rooms[1].Name))
				moveMap[nextAntID] = fmt.Sprintf("L%d-%s", nextAntID, path.Rooms[1].Name)

				nextAntID++
				path.AntsAssigned--
			}
		}

		// if len(moves) > 0 {
		// 	fmt.Println(strings.Join(moves, " "))
		// }

		//To sort the ants by their ID
		if len(moveMap) > 0 {
			var keys []int
			for k := range moveMap {
				keys = append(keys, k)
			}
			sort.Ints(keys)

			var moves []string
			for _, k := range keys {
				moves = append(moves, moveMap[k])
			}
			fmt.Println(strings.Join(moves, " "))
		}
	}
}
