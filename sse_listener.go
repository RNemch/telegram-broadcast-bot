package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/r3labs/sse/v2"
)

// В функции, которая обрабатывает события хода, добавим проверку окружения групп:
func listenToSSE(bot *tgbotapi.BotAPI, gameID string, gameState *GameState) {
	log.Printf("Подключаемся к SSE для игры с ID %s", gameID)

	ctx, cancel := context.WithCancel(context.Background())

	host := os.Getenv("HOST")

	client := sse.NewClient(
		fmt.Sprintf("%sapi/v1/stream/broadcast/%s", host, gameID),
	)

	gameState.ID = gameID

	err := client.SubscribeWithContext(ctx, "move", func(msg *sse.Event) {

		switch string(msg.Event) {

		case "move":
			var move Move
			if err := json.Unmarshal(msg.Data, &move); err != nil {
				log.Printf("Ошибка при парсинге события move: %v", err)
				return
			}

			switch move.Move.Col {
			case 1:
				gameState.Board[move.Move.R][move.Move.C] = 1
				gameState.captureStones(move.Move.R, move.Move.C, 1)
			case 2:
				gameState.Board[move.Move.R][move.Move.C] = 2
				gameState.captureStones(move.Move.R, move.Move.C, 2)
			}

			gameState.LastMove = move.Move

			if gameState.FirstMsg {
				editBoardImage(
					bot,
					gameState.MessageID,
					gameState.Board,
					gameState.BoardSize,
					gameState,
				)
			} else {
				log.Println("Ошибка: Первоначальное сообщение с доской не отправлено!")
			}

		case "env":
			var eventData EventData
			if err := json.Unmarshal(msg.Data, &eventData); err != nil {
				log.Printf("Ошибка при парсинге события env: %v", err)
				return
			}

			gameState.BoardSize = eventData.Settings.BoardSize
			gameState.Board = make([][]int, gameState.BoardSize)
			for i := range gameState.Board {
				gameState.Board[i] = make([]int, gameState.BoardSize)
			}

			gameState.Caption = fmt.Sprintf(
				"%s (b) - %s (w)",
				eventData.BlackPlayer.Nick,
				eventData.WhitePlayer.Nick,
			)

			setBoardFromTree(gameState.Board, eventData.Tree, gameState)
			sendFirstBoardMessage(bot, gameState)

		case "result":
			var result ResultEvent
			if err := json.Unmarshal(msg.Data, &result); err != nil {
				log.Printf("Ошибка при парсинге события result: %v", err)
				return
			}

			var winner string
			switch result.Result.Winner {
			case 1:
				winner = "B"
			case 2:
				winner = "W"
			}

			var resultStr string
			switch result.Result.Reason {
			case 1:
				resultStr = "R"
			case 2:
				resultStr = fmt.Sprint(result.Result.Score.Value / 100)
			case 3:
				resultStr = "T"
			}

			gameState.Caption = fmt.Sprintf(
				"%s, результат: %s+%s",
				gameState.Caption,
				winner,
				resultStr,
			)

			if gameState.FirstMsg {
				editBoardImage(
					bot,
					gameState.MessageID,
					gameState.Board,
					gameState.BoardSize,
					gameState,
				)
			}
			cancel()
		}
	})

	if err != nil {
		log.Printf("Ошибка подключения к SSE: %v", err)
	}
}

func setBoardFromTree(board [][]int, node TreeNode, gameState *GameState) {
	board[node.Mv.R][node.Mv.C] = node.Mv.Col

	gameState.captureStones(node.Mv.R, node.Mv.C, node.Mv.Col)
	gameState.LastMove = node.Mv

	if len(node.Ch) > 0 {
		for _, child := range node.Ch {
			setBoardFromTree(board, child, gameState)
		}
	}
}

// Функция захвата камней
func (gameState *GameState) captureStones(x, y, color int) {
	checkAndCaptureGroups(gameState.Board, x, y, color, gameState)
}

// Направления для проверки соседей: вверх, вниз, влево, вправо
var directions = [][2]int{
	{-1, 0},
	{1, 0},
	{0, -1},
	{0, 1},
}

// Функция для поиска группы камней, начиная с клетки (x, y)
func findGroup(board [][]int, x, y int) *Group {
	color := board[x][y]
	visited := make(map[[2]int]bool)
	group := &Group{
		color: color,
	}

	var stack [][2]int
	stack = append(stack, [2]int{x, y})

	for len(stack) > 0 {
		coord := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		cx, cy := coord[0], coord[1]

		if visited[coord] {
			continue
		}
		visited[coord] = true
		group.stones = append(group.stones, coord)

		for _, dir := range directions {
			nx, ny := cx+dir[0], cy+dir[1]
			if isInBounds(board, nx, ny) {
				if board[nx][ny] == color && !visited[[2]int{nx, ny}] {
					stack = append(stack, [2]int{nx, ny})
				} else if board[nx][ny] == 0 {
					group.liberties = append(group.liberties, [2]int{nx, ny})
				}
			}
		}
	}

	return group
}

func isCaptured(group *Group) bool {
	return len(group.liberties) == 0
}

func captureGroup(board [][]int, group *Group) {
	for _, stone := range group.stones {
		x, y := stone[0], stone[1]
		board[x][y] = 0
	}
}

func isInBounds(board [][]int, x, y int) bool {
	return x >= 0 && x < len(board) && y >= 0 && y < len(board[0])
}

func checkAndCaptureGroups(board [][]int, x, y, color int, gameState *GameState) {
	directions := [][2]int{
		{-1, 0}, {1, 0}, {0, -1}, {0, 1},
	}

	for _, dir := range directions {
		nx, ny := x+dir[0], y+dir[1]
		if isInBounds(board, nx, ny) && board[nx][ny] != 0 && board[nx][ny] != color {
			group := findGroup(board, nx, ny)
			if isCaptured(group) {
				captureGroup(board, group)
				if group.color == 1 {
					gameState.CapturedBlack += len(group.stones)
				} else {
					gameState.CapturedWhite += len(group.stones)
				}
			}
		}
	}
}
