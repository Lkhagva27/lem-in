package main

type Room struct {
	Name    string  // Name of room
	X, Y    int     // Coordinate
	Links   []*Room // Connected rooms
	IsStart bool
	IsEnd   bool
	Blocked bool
}

type Ant struct {
	ID   int
	Room *Room
}

type Colony struct {
	Ants  []*Ant
	Rooms map[string]*Room
	Start *Room
	End   *Room
}

type Path struct {
	Rooms        []*Room
	AntsAssigned int   //total number of moving ants on this road
	Positions    []int //the ant ID on each room (0=empty)
}
