package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . filename.txt")
		return
	}

	colony, err := ReadColony(os.Args[1])
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	fmt.Println("Ant count:", len(colony.Ants))
	fmt.Println("Room count:", len(colony.Rooms))
	fmt.Println("Start room:", colony.Start.Name)
	fmt.Println("End room:", colony.End.Name)

	// some parts in this code are commented (just like bellow),
	// it was part of the tests when this program was still a WIP

	// for name, room := range colony.Rooms {
	// 	fmt.Println("Room:", name, "Links:", len(room.Links))
	// }

	// for name, room := range colony.Rooms {
	// 	fmt.Println("Room:", name)
	// 	for _, rooml := range room.Links {
	// 		fmt.Println("Links:", rooml.Name)
	// 	}
	// }

	pathsRaw := FindAllPaths(colony)
	if len(pathsRaw) == 0 {
		fmt.Println("ERROR: no path found")
		return
	}

	// for i, path := range pathsRaw {
	// 	fmt.Printf("Path %d (length=%d): ", i+1, len(path))
	// 	for j, room := range path {
	// 		if j > 0 {
	// 			fmt.Print(" -> ")
	// 		}
	// 		fmt.Print(room.Name)
	// 	}
	// 	fmt.Println()
	// }

	paths := DistributeAnts(colony, pathsRaw)

	// fmt.Println("---- DISTRIBUTION RESULT ----")
	// for i, p := range paths {
	// 	fmt.Printf("Path %d: ", i+1)

	// 	for j, room := range p.Rooms {
	// 		if j > 0 {
	// 			fmt.Print(" -> ")
	// 		}
	// 		fmt.Print(room.Name)
	// 	}

	// 	fmt.Printf(" | Length=%d | AntsAssigned=%d\n",
	// 		len(p.Rooms),
	// 		p.AntsAssigned,
	// 	)
	// }
	// fmt.Println("-----------------------------")

	data, err := os.ReadFile(os.Args[1])

	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	fmt.Println(string(data))

	MoveAntsMulti(colony, paths)
}

// ReadColony takes the start file and stock informations about the colony in the Colony struct
func ReadColony(filename string) (*Colony, error) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Failed to open file:", err)
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	colony := &Colony{Rooms: make(map[string]*Room)}

	scanner := bufio.NewScanner(file)

	var numAnts int
	lineNum := 0

	for scanner.Scan() {
		line := scanner.Text()
		lineNum++

		if numAnts == 0 {
			numAnts, err = strconv.Atoi(line)
			if err != nil {
				return nil, fmt.Errorf("invalid number of ants at line %d", lineNum)
			}
			continue
		}

		if strings.HasPrefix(line, "##start") || strings.HasPrefix(line, "##end") {
			isStart := strings.HasPrefix(line, "##start")
			if !scanner.Scan() {
				return nil, fmt.Errorf("expected room after %s", line)
			}

			roomLine := scanner.Text()
			parts := strings.Fields(roomLine)

			if len(parts) != 3 {
				return nil, fmt.Errorf("invalid room format at line %d", lineNum)
			}
			x, _ := strconv.Atoi(parts[1])
			y, _ := strconv.Atoi(parts[2])
			room := &Room{Name: parts[0], X: x, Y: y, IsStart: isStart, IsEnd: !isStart}
			colony.Rooms[room.Name] = room
			if isStart {
				colony.Start = room
			} else {
				colony.End = room
			}
			continue
		}

		if strings.Contains(line, "-") {
			rooms := strings.Split(line, "-")
			if len(rooms) != 2 {
				return nil, fmt.Errorf("invalid link format at line %d", lineNum)
			}
			r1, ok1 := colony.Rooms[rooms[0]]
			r2, ok2 := colony.Rooms[rooms[1]]
			if !ok1 || !ok2 {
				return nil, fmt.Errorf("link to unknown room at line %d", lineNum)
			}
			r1.Links = append(r1.Links, r2)
			r2.Links = append(r2.Links, r1)
		} else {
			// Room
			parts := strings.Fields(line)
			if len(parts) != 3 {
				return nil, fmt.Errorf("invalid room format at line %d", lineNum)
			}
			x, _ := strconv.Atoi(parts[1])
			y, _ := strconv.Atoi(parts[2])
			room := &Room{Name: parts[0], X: x, Y: y}
			colony.Rooms[room.Name] = room
		}
	}

	// Create ants
	for i := 1; i <= numAnts; i++ {
		ant := &Ant{ID: i, Room: colony.Start}
		colony.Ants = append(colony.Ants, ant)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("error reading file:", err)
	}

	return colony, nil
}

// BFS finds the shortest path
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

// FindAllPaths will "draw" the rooms and corridors of the colony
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

// DistributeAnts distribute the ants through the different paths to avoid blockages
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

// this function is pretty simple, it moves the ants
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
