package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ReadColony takes the start file and builds the rooms and the links between them,
// it also creates the ants and assigns them to the start room.
// It returns a pointer to the Colony struct that contains all the information about the colony
// (rooms, ants, start and end room).
func ReadColony(filename string) (*Colony, error) {
	file, err := os.Open("/files/" + filename)
	if err != nil {
		fmt.Println("Failed to open file:", err)
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Println("Failed to close file:", err)
		}
	}(file)

	colony := &Colony{Rooms: make(map[string]*Room)}

	scanner := bufio.NewScanner(file)

	var numAnts int
	lineNum := 0

	for scanner.Scan() {
		line := scanner.Text()
		lineNum++

		// Initialize ants count
		if numAnts == 0 {
			numAnts, err = strconv.Atoi(line)
			if err != nil {
				return nil, fmt.Errorf("invalid number of ants at line %d", lineNum)
			}
			continue
		}

		// Building the rooms
		if strings.HasPrefix(line, "##start") || strings.HasPrefix(line, "##end") {
			// Checking if it's start room
			isStart := strings.HasPrefix(line, "##start")
			// We check if there is a room line after the start/end line (to understand how, check documentation of the func Scan from bufio.Reader)
			if !scanner.Scan() {
				return nil, fmt.Errorf("expected room after %s", line)
			}

			roomLine := scanner.Text()
			parts := strings.Fields(roomLine)

			// Here we are building the room and adding it to the colony
			if len(parts) != 3 { // We want exactly 3 parts: name, x, y
				return nil, fmt.Errorf("invalid room format at line %d", lineNum)
			}
			x, _ := strconv.Atoi(parts[1])
			y, _ := strconv.Atoi(parts[2])                                               // We can ignore errors here since we assume the input is well-formed
			room := &Room{Name: parts[0], X: x, Y: y, IsStart: isStart, IsEnd: !isStart} // Building the room with Name, X, Y and whether it's start or end
			colony.Rooms[room.Name] = room                                               // Adding the room to the colony
			// We also set the start or end room in the colony struct
			if isStart {
				colony.Start = room
			} else {
				colony.End = room
			}
			continue
		}

		// Building links between rooms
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
			// If it's not a link, it must be a room definition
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
