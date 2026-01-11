package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/r3labs/sse/v2"
)

// В функции, которая обрабатывает события хода, добавим проверку окружения групп:
func listenToSSE(bot *tgbotapi.BotAPI, gameID string, gameState *GameState) {
	log.Printf("Подключаемся к SSE для игры с ID %s", gameID)

	ctx, cancel := context.WithCancel(context.Background())

	client := sse.NewClient(
		fmt.Sprintf("https://dev.sputnik-go.com/api/v1/stream/broadcast/%s", gameID),
	)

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
					gameState.ChatID,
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
			sendFirstBoardMessage(bot, gameState.ChatID, gameState)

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
					gameState.ChatID,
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

// Обновленная версия setBoardFromTree с учетом захвата пленных камней
func setBoardFromTree(board [][]int, node TreeNode, gameState *GameState) {
	// Устанавливаем камень на доску
	board[node.Mv.R][node.Mv.C] = node.Mv.Col

	// Обрабатываем захват камней для этого хода
	gameState.captureStones(node.Mv.R, node.Mv.C, node.Mv.Col)
	gameState.LastMove = node.Mv

	// Если есть дочерние узлы (следующие ходы), обрабатываем их рекурсивно
	if len(node.Ch) > 0 {
		for _, child := range node.Ch {
			setBoardFromTree(board, child, gameState)
		}
	}
}

// Функция захвата камней
func (gameState *GameState) captureStones(x, y, color int) {
	// Проверяем соседей на наличие групп противоположного цвета
	checkAndCaptureGroups(gameState.Board, x, y, color, gameState)
}

// Направления для проверки соседей: вверх, вниз, влево, вправо
var directions = [][2]int{
	{-1, 0}, // Вверх
	{1, 0},  // Вниз
	{0, -1}, // Влево
	{0, 1},  // Вправо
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

	// Поиск всех камней в группе
	for len(stack) > 0 {
		coord := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		cx, cy := coord[0], coord[1]

		if visited[coord] {
			continue
		}
		visited[coord] = true
		group.stones = append(group.stones, coord)

		// Проверка соседей
		for _, dir := range directions {
			nx, ny := cx+dir[0], cy+dir[1]
			if isInBounds(board, nx, ny) {
				if board[nx][ny] == color && !visited[[2]int{nx, ny}] {
					stack = append(stack, [2]int{nx, ny})
				} else if board[nx][ny] == 0 {
					// Добавляем клетку в либертии
					group.liberties = append(group.liberties, [2]int{nx, ny})
				}
			}
		}
	}

	return group
}

// Проверка на окруженность группы
func isCaptured(group *Group) bool {
	// Если у группы есть хотя бы одна либертия, она не окружена
	return len(group.liberties) == 0
}

// Функция для захвата (удаления) группы с доски
func captureGroup(board [][]int, group *Group) {
	for _, stone := range group.stones {
		x, y := stone[0], stone[1]
		board[x][y] = 0 // Удаляем камень с доски
	}
}

// Проверка, что координаты в пределах доски
func isInBounds(board [][]int, x, y int) bool {
	return x >= 0 && x < len(board) && y >= 0 && y < len(board[0])
}

// Функция для проверки группы противоположного цвета и захвата камней
func checkAndCaptureGroups(board [][]int, x, y, color int, gameState *GameState) {
	// Направления для проверки соседей
	directions := [][2]int{
		{-1, 0}, {1, 0}, {0, -1}, {0, 1},
	}

	// Для каждого соседа (x, y) проверяем, является ли он камнем противоположного цвета
	for _, dir := range directions {
		nx, ny := x+dir[0], y+dir[1]
		if isInBounds(board, nx, ny) && board[nx][ny] != 0 && board[nx][ny] != color {
			// Если это камень противоположного цвета, проверяем, окружена ли его группа
			group := findGroup(board, nx, ny)
			if isCaptured(group) {
				// Если группа окружена, захватываем её
				captureGroup(board, group)
				// Обновляем счет пленных камней
				if group.color == 1 {
					// Чёрные камни
					gameState.CapturedBlack += len(group.stones)
				} else {
					// Белые камни
					gameState.CapturedWhite += len(group.stones)
				}
			}
		}
	}
}
