package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func editBoardImage(bot *tgbotapi.BotAPI, messageID int, board [][]int, boardSize int, gameState *GameState) {
	imgBuf, err := generateBoardImage(board, boardSize, gameState)
	if err != nil {
		log.Printf("Ошибка при генерации: %v", err)
		return
	}

	file := tgbotapi.FileBytes{
		Name:  "board.png",
		Bytes: imgBuf.Bytes(),
	}

	media := tgbotapi.NewInputMediaPhoto(file)
	media.Caption = gameState.Caption

	editMedia := tgbotapi.EditMessageMediaConfig{
		BaseEdit: tgbotapi.BaseEdit{
			MessageID: messageID,
		},
		Media: media,
	}

	chatID, err := convertChatID(gameState)
	if err != nil {
		log.Printf("Ошибка при преобразовании chatID: %v", err)
		return
	}

	switch v := chatID.(type) {
	case int64:
		editMedia.ChatID = v
	case string:
		editMedia.ChannelUsername = v
	}

	// Формируем клавиатуру
	host := os.Getenv("HOST")
	link := fmt.Sprintf("%sbroadcast/%s", host, gameState.ID)

	editMedia.ReplyMarkup = &tgbotapi.InlineKeyboardMarkup{
		InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{
			{
				tgbotapi.NewInlineKeyboardButtonURL("Открыть партию", link),
			},
		},
	}

	_, err = bot.Send(editMedia)
	if err != nil {
		log.Printf("Ошибка при редактировании изображения: %v", err)
	}
}

func generateBoardImage(board [][]int, boardSize int, gameState *GameState) (*bytes.Buffer, error) {
	const cellSize = 30
	offset := cellSize
	imgWidth := (boardSize + 1) * cellSize
	imgHeight := (boardSize + 1) * cellSize

	img := image.NewRGBA(image.Rect(0, 0, imgWidth, imgHeight))
	boardColor := color.RGBA{252, 212, 150, 255}
	draw.Draw(img, img.Bounds(), &image.Uniform{boardColor}, image.Point{}, draw.Src)

	gridColor := color.RGBA{0, 0, 0, 255}

	for i := 0; i < boardSize; i++ {

		drawLine(img, offset+i*cellSize, offset, offset+i*cellSize, offset+(boardSize-1)*cellSize, gridColor)

		drawLine(img, offset, offset+i*cellSize, offset+(boardSize-1)*cellSize, offset+i*cellSize, gridColor)
	}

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
		return nil, fmt.Errorf("ошибка при сохранении изображения: %v", err)
	}

	return buf, nil
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 int, col color.Color) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx, sy := 1, 1
	if x1 > x2 { sx = -1 }
	if y1 > y2 { sy = -1 }
	err := dx - dy
	for {
		img.Set(x1, y1, col)
		if x1 == x2 && y1 == y2 { break }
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
	if x < 0 { return -x }
	return x
}

// Преобразование TargetChatID в int64 или string
func convertChatID(gameState *GameState) (interface{}, error) {
	if gameState.TargetChatIDInt64 != 0 {
		return gameState.TargetChatIDInt64, nil
	}
	if gameState.TargetChatIDString != "" {
		return gameState.TargetChatIDString, nil
	}
	return nil, fmt.Errorf("не удалось найти корректный chatID")
}

func sendFirstBoardMessage(bot *tgbotapi.BotAPI, gameState *GameState) {
	imgBuf, err := generateBoardImage(gameState.Board, gameState.BoardSize, gameState)
	if err != nil {
		log.Printf("Ошибка при генерации изображения: %v", err)
		return
	}

	chatID, err := convertChatID(gameState)
	if err != nil {
		log.Printf("Ошибка при преобразовании chatID: %v", err)
		return
	}

	var photo tgbotapi.PhotoConfig
	file := tgbotapi.FileBytes{Name: "board.png", Bytes: imgBuf.Bytes()}

	switch v := chatID.(type) {
	case int64:
		photo = tgbotapi.NewPhoto(v, file)
	case string:
		photo = tgbotapi.PhotoConfig{
			BaseFile: tgbotapi.BaseFile{
				BaseChat: tgbotapi.BaseChat{
					ChannelUsername: v,
				},
				File: file,
			},
		}
	default:
		log.Printf("Ошибка: Неподдерживаемый тип chatID: %T", chatID)
		return
	}

	photo.Caption = gameState.Caption
	host := os.Getenv("HOST")
	link := fmt.Sprintf("%sbroadcast/%s", host, gameState.ID)

	photo.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("Открыть партию", link),
		),
	)

	msg, err := bot.Send(photo)
	if err != nil {
		log.Printf("Ошибка при отправке сообщения: %v", err)
		return
	}

	gameState.MessageID = msg.MessageID
	gameState.FirstMsg = true
	log.Printf("Первое сообщение отправлено в чат. MessageID: %d", msg.MessageID)
}
