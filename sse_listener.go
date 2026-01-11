package main

import (
	"encoding/json"
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/r3labs/sse/v2"
)

func listenToSSE(bot *tgbotapi.BotAPI, gameID string, gameState *GameState) {
	log.Printf("Подключаемся к SSE для игры с ID %s", gameID)
	client := sse.NewClient(fmt.Sprintf("https://dev.sputnik-go.com/api/v1/stream/broadcast/%s", gameID))

	err := client.Subscribe("move", func(msg *sse.Event) {
		log.Printf("Получено событие: %s", string(msg.Data))

		if string(msg.Event) == "move" {
			log.Printf("Обрабатываем событие move")

			var move Move
			err := json.Unmarshal(msg.Data, &move)
			if err != nil {
				log.Printf("Ошибка при парсинге события move: %v", err)
				return
			}

			if move.Move.Col == 1 {
				gameState.Board[move.Move.R][move.Move.C] = 1 // Черный
			} else if move.Move.Col == 2 {
				gameState.Board[move.Move.R][move.Move.C] = 2 // Белый
			}

			if gameState.FirstMsg {
				editBoardImage(bot, gameState.ChatID, gameState.MessageID, gameState.Board, gameState.BoardSize)
			} else {
				log.Println("Ошибка: Первоначальное сообщение с доской не отправлено!")
			}
		}

		if string(msg.Event) == "env" {
			log.Printf("Получено событие env: %s", string(msg.Data))

			var eventData EventData
			err := json.Unmarshal(msg.Data, &eventData)
			if err != nil {
				log.Printf("Ошибка при парсинге события env: %v", err)
				return
			}

			gameState.BoardSize = eventData.Settings.BoardSize
			log.Printf("Размер доски установлен: %d", gameState.BoardSize)

			gameState.Board = make([][]int, gameState.BoardSize)
			for i := range gameState.Board {
				gameState.Board[i] = make([]int, gameState.BoardSize)
			}

			setBoardFromTree(gameState.Board, eventData.Tree)

			sendFirstBoardMessage(bot, gameState.ChatID, gameState)
		}
	})

	if err != nil {
		log.Fatalf("Ошибка подключения к SSE: %v", err)
	}
}

func setBoardFromTree(board [][]int, node TreeNode) {
	board[node.Mv.R][node.Mv.C] = node.Mv.Col

	if len(node.Ch) > 0 {
		for _, child := range node.Ch {
			setBoardFromTree(board, child)
		}
	}
}
