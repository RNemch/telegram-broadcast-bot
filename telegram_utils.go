package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Редактирование сообщения с изображением доски
func editBoardImage(bot *tgbotapi.BotAPI, chatID int64, messageID int, board [][]int, boardSize int, gameState *GameState) {
	imgBuf, err := generateBoardImage(board, boardSize, gameState)
	if err != nil {
		log.Printf("Ошибка при генерации: %v", err)
		return
	}

	// Создаем файл для отправки
	file := tgbotapi.FileBytes{
		Name:  "board.png",
		Bytes: imgBuf.Bytes(),
	}

	media := tgbotapi.NewInputMediaPhoto(file)
	media.Caption = gameState.Caption

	editMedia := tgbotapi.EditMessageMediaConfig{
		BaseEdit: tgbotapi.BaseEdit{
			ChatID:    chatID,
			MessageID: messageID,
		},
		Media: media,
	}

	_, err = bot.Send(editMedia)
	if err != nil {
		log.Printf("Ошибка при редактировании изображения: %v", err)
	}
}

// Генерация изображения доски
func generateBoardImage(board [][]int, boardSize int, gameState *GameState) (*bytes.Buffer, error) {
	const cellSize = 30
	// Смещение в одну клетку
	offset := cellSize
	imgWidth := (boardSize + 1) * cellSize
	imgHeight := (boardSize + 1) * cellSize

	img := image.NewRGBA(image.Rect(0, 0, imgWidth, imgHeight))
	boardColor := color.RGBA{252, 212, 150, 255}
	draw.Draw(img, img.Bounds(), &image.Uniform{boardColor}, image.Point{}, draw.Src)

	gridColor := color.RGBA{0, 0, 0, 255}

	// Отрисовка сетки с учетом отступа
	for i := range make([]int, boardSize) {
		// Вертикальные линии
		drawLine(img, offset+i*cellSize, offset, offset+i*cellSize, offset+(boardSize-1)*cellSize, gridColor)
		// Горизонтальные линии
		drawLine(img, offset, offset+i*cellSize, offset+(boardSize-1)*cellSize, offset+i*cellSize, gridColor)
	}

	// Отрисовка камней с учетом отступа
	for r, row := range board {
		for c, cell := range row {
			x := offset + c*cellSize
			y := offset + r*cellSize

			switch cell {
			case 1:
				drawStone(img, x, y, cellSize/2, color.RGBA{0, 0, 0, 255})
				if gameState.LastMove.C == c && gameState.LastMove.R == r {
					drawStone(img, x, y, cellSize/5, color.RGBA{255, 255, 255, 255})
				}
			case 2:
				drawStone(img, x, y, cellSize/2, color.RGBA{255, 255, 255, 255})
				if gameState.LastMove.C == c && gameState.LastMove.R == r {
					drawStone(img, x, y, cellSize/5, color.RGBA{0, 0, 0, 255})
				}
			}
		}
	}

	buf := new(bytes.Buffer)
	err := png.Encode(buf, img)
	if err != nil {
		return nil, fmt.Errorf("Ошибка при сохранении изображения: %v", err)
	}

	return buf, nil
}

// Рисование линии
func drawLine(img *image.RGBA, x1, y1, x2, y2 int, col color.Color) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	if x1 > x2 {
		sx = -1
	}
	sy := 1
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy
	for {
		img.Set(x1, y1, col)
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := err * 2
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

// Рисование камня
func drawStone(img *image.RGBA, x, y, radius int, col color.Color) {
	for i := -radius; i <= radius; i++ {
		for j := -radius; j <= radius; j++ {
			if i*i+j*j <= radius*radius {
				img.Set(x+i, y+j, col)
			}
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Отправка первого сообщения с изображением доски
func sendFirstBoardMessage(bot *tgbotapi.BotAPI, chatID int64, gameState *GameState) {
	imgBuf, err := generateBoardImage(gameState.Board, gameState.BoardSize, gameState)
	if err != nil {
		log.Printf("Ошибка при генерации изображения: %v", err)
		return
	}

	photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileBytes{
		Name:  "board.png",
		Bytes: imgBuf.Bytes(),
	})

	photo.Caption = gameState.Caption

	msg, err := bot.Send(photo)
	if err != nil {
		log.Printf("Ошибка при отправке сообщения: %v", err)
		return
	}

	gameState.MessageID = msg.MessageID
	gameState.FirstMsg = true
	log.Printf("Первое сообщение отправлено. ID: %d", msg.MessageID)
}
