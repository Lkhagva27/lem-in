package main

import (
	"fmt"
	"sort"
	"strings"
)

func FindAllPaths(colony *Colony) [][]*Room {

	var paths [][]*Room
	visited := map[string]bool{}

	var dfs func(*Room,[]*Room)

	dfs = func(cur *Room,path []*Room){

		if cur == colony.End {
			cp := append([]*Room{},path...)
			paths = append(paths,cp)
			return
		}

		for _,n := range cur.Links {

			if !visited[n.Name] {

				visited[n.Name] = true
				dfs(n,append(path,n))
				visited[n.Name] = false
			}
		}
	}

	visited[colony.Start.Name] = true
	dfs(colony.Start,[]*Room{colony.Start})

	// sort.Slice(paths,func(i,j int)bool{
	// 	return len(paths[i]) < len(paths[j])
	// })

	return paths
}

func overlap(p1,p2 []*Room) bool {

	for i:=1;i<len(p1)-1;i++{
		for j:=1;j<len(p2)-1;j++{
			if p1[i].Name == p2[j].Name {
				return true
			}
		}
	}

	return false
}

func compatible(set [][]*Room,path []*Room) bool {

	for _,p := range set{
		if overlap(p,path){ return false }
	}

	return true
}

func estimateTurns(paths [][]*Room,ants int) int {

	load := make([]int,len(paths))

	for i:=0;i<ants;i++{

		best := 0

		for j:=1;j<len(paths);j++{
			if len(paths[j])+load[j] < len(paths[best])+load[best] {
				best = j
			}
		}

		load[best]++
	}

	maxTurn := 0

	for i,p := range paths{
		t := len(p)+load[i]-1
		if t > maxTurn { maxTurn = t }
	}

	return maxTurn
}

func FindBestCombination(paths [][]*Room, ants int) [][]*Room {

	var best [][]*Room
	bestTurns := 1<<31-1

	var dfs func(int,[][]*Room)

	dfs = func(start int,current [][]*Room){

		if len(current)>0{

			turns := estimateTurns(current,ants)

			if turns < bestTurns {

				bestTurns = turns
				best = make([][]*Room,len(current))
				copy(best,current)
			}
		}

		for i:=start;i<len(paths);i++{

			if compatible(current,paths[i]){

				next := append([][]*Room{},current...)
				next = append(next,paths[i])

				dfs(i+1,next)
			}
		}
	}

	dfs(0,[][]*Room{})

	sort.Slice(best,func(i,j int)bool{
		return len(best[i]) < len(best[j])
	})

	return best
}

// DistributeAnts distribute the ants through the different paths to avoid blockages and minimize the total time to move all ants from start to end.
// It returns a slice of Path structs, each containing a path and the number of ants assigned to it.
func DistributeAntsOptimized(paths [][]*Room, ants int) []*Path {

	var result []*Path

	for _,p := range paths{
		path := &Path{
			Rooms:p,
			Positions:make([]int,len(p)),
		}
		result = append(result,path)
	}

	for i:=0;i<ants;i++{

		best := result[0]

		for _,p := range result{

			if len(p.Rooms)+p.AntsAssigned <
			len(best.Rooms)+best.AntsAssigned {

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

		moveMap := map[int]string{}

		// ---------- 1. Move ants forward ----------
		for _, path := range paths {

			for i := len(path.Rooms) - 1; i > 0; i-- {

				if path.Positions[i-1] == 0 {
					continue
				}

				antID := path.Positions[i-1]

				// End room always free
				if path.Rooms[i].IsEnd || path.Positions[i] == 0 {

					path.Positions[i] = antID
					path.Positions[i-1] = 0

					moveMap[antID] =
						fmt.Sprintf("L%d-%s", antID, path.Rooms[i].Name)

					if path.Rooms[i].IsEnd {
						finished++
						path.Positions[i] = 0
					}
				}
			}
		}

		// ---------- 2. Spawn new ants ----------
		for _, path := range paths {

			if nextAntID > totalAnts || path.AntsAssigned == 0 {
				continue
			}

			// start -> end special case
			if len(path.Rooms) == 2 {

				moveMap[nextAntID] =
					fmt.Sprintf("L%d-%s", nextAntID, path.Rooms[1].Name)

				nextAntID++
				path.AntsAssigned--
				finished++

				continue
			}

			// normal spawn
			if path.Positions[1] == 0 {

				path.Positions[1] = nextAntID

				moveMap[nextAntID] =
					fmt.Sprintf("L%d-%s", nextAntID, path.Rooms[1].Name)

				nextAntID++
				path.AntsAssigned--
			}
		}

		// ---------- 3. Print sorted moves ----------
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
