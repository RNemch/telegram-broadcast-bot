package main

type GameState struct {
	Board     [][]int
	MessageID int
	ChatID    int64
	BoardSize int
	FirstMsg  bool
}

type Move struct {
	Move struct {
		R   int `json:"r"`
		C   int `json:"c"`
		Col int `json:"col"`
	} `json:"move"`
	NodeID int `json:"node_id"`
}

type Settings struct {
	BoardSize int `json:"board_size"`
}

type MoveCoord struct {
	R   int `json:"r"`
	C   int `json:"c"`
	Col int `json:"col"`
}

type TreeNode struct {
	ID int        `json:"id"`
	Mv MoveCoord  `json:"mv"`
	Ch []TreeNode `json:"ch"`
}

type EventData struct {
	Settings Settings `json:"settings"`
	Tree     TreeNode `json:"tree"`
}
