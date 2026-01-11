package main

import (
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func handleCommands(bot *tgbotapi.BotAPI, update tgbotapi.Update, gameState *GameState) {
	var command string
	var chatID int64

	// Если это сообщение в чате
	if update.Message != nil {
		command = update.Message.Text
		chatID = update.Message.Chat.ID
	} else if update.ChannelPost != nil {
		// Если это сообщение в канале
		command = update.ChannelPost.Text
		chatID = update.ChannelPost.Chat.ID
	} else {
		log.Println("Не получено ни сообщения, ни поста в канале")
		return
	}

	log.Printf("Получена команда: %s", command)

	// Обрабатываем команду "/addBroadcast <gameID>"
	if strings.HasPrefix(command, "/addBroadcast ") {
		gameID := command[14:] // Извлекаем ID из строки команды

		// Запоминаем chatID, так как оно нужно для отправки первого сообщения
		gameState.ChatID = chatID
		log.Println("ID канала:", chatID)

		// Подключаемся к SSE для получения данных
		log.Println("Подключение к SSE...", gameID)
		listenToSSE(bot, gameID, gameState)

	} else {
		log.Printf("Неверная команда: %s\n", command)
	}
}

func main() {
	// Инициализация бота с токеном
	bot, err := tgbotapi.NewBotAPI("8209148744:AAGZufl7zEfnyOKwYhm3prmgm0CH2oIyQXc")
	if err != nil {
		log.Fatal(err)
	}

	// Начальное состояние игры
	gameState := &GameState{}

	// Получаем обновления от Telegram
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	// Настройка получения обновлений
	updates := bot.GetUpdatesChan(u)

	// Основной цикл обработки обновлений
	for update := range updates {
		handleCommands(bot, update, gameState)
	}

	select {}
}
