package main

import (
	"fmt"
	"os"
)

// some parts in this code are commented (just like bellow),
// it was part of the tests when this program was still a WIP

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

	// for name, room := range colony.Rooms {
	// 	fmt.Println("Room:", name, "Links:", len(room.Links))
	// }

	// for name, room := range colony.Rooms {
	// 	fmt.Println("Room:", name)
	// 	for _, roomL := range room.Links {
	// 		fmt.Println("Links:", roomL.Name)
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

	best := FindBestCombination(pathsRaw, len(colony.Ants))

	// for i, path := range best {
	// 	fmt.Printf("Path %d (length=%d): ", i+1, len(path))
	// 	for j, room := range path {
	// 		if j > 0 {
	// 			fmt.Print(" -> ")
	// 		}
	// 		fmt.Print(room.Name)
	// 	}
	// 	fmt.Println()
	// }

	paths := DistributeAntsOptimized(best, len(colony.Ants))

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
