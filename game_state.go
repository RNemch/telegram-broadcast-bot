package main

type GameState struct {
	ID            string
	Board         [][]int
	MessageID     int
	ChatID        int64
	TargetChatIDInt64 int64
	TargetChatIDString string
	BoardSize     int
	FirstMsg      bool
	CapturedBlack int
	CapturedWhite int
	Caption       string
	LastMove      MoveCoord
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

type Player struct {
	ID   string `json:"id"`
	Nick string `json:"nick"`
	Type string `json:"type"`
}

type EventData struct {
	Settings    Settings `json:"settings"`
	Tree        TreeNode `json:"tree"`
	BlackPlayer Player   `json:"black_player"`
	WhitePlayer Player   `json:"white_player"`
}

// Определение структуры для группы камней
type Group struct {
	color     int      // Цвет группы (черный или белый)
	stones    [][2]int // Список координат камней группы
	liberties [][2]int // Список свободных клеток (либертии)
}

type ResultEvent struct {
	Result Result `json:"Result"`
}

type Result struct {
	Winner int `json:"winner"`
	Reason int `json:"reason"`
	Score  struct {
		Value int `json:"value"`
		Units int `json:"units"`
	} `json:"score"`
}
