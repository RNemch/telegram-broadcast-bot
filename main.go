package main

import (
	"log"
	"os"
	"strings"
	"strconv" // Для работы с числами
	"github.com/joho/godotenv"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Функция для обработки команд
func handleCommands(bot *tgbotapi.BotAPI, update tgbotapi.Update, gameState *GameState) {
	var command string

	if update.Message != nil && update.Message.Chat.IsPrivate() {
		command = update.Message.Text
	} else {
		log.Println("Команды принимаются только в личных сообщениях боту.")
		return
	}

	log.Printf("Получена команда: %s", command)

	if strings.HasPrefix(command, "/addBroadcast ") {
        args := strings.Split(command[14:], " ")
        if len(args) != 2 {
            log.Println("Неверный формат команды")
            return
        }
        gameID := args[0]
        targetChatIDStr := args[1]
        userID := update.Message.From.ID // ID того, кто пишет боту

        // 1. Подготавливаем правильный конфиг
        config := tgbotapi.GetChatMemberConfig{
            ChatConfigWithUser: tgbotapi.ChatConfigWithUser{
                UserID: userID,
            },
        }

        // Проверяем, число это или юзернейм, и записываем в ChatConfig
        if chatID, err := strconv.ParseInt(targetChatIDStr, 10, 64); err == nil {
            config.ChatID = chatID
        } else {
            config.SuperGroupUsername = targetChatIDStr
        }

        // 2. Теперь передаем config в метод
        member, err := bot.GetChatMember(config)
        if err != nil {
            log.Printf("Ошибка проверки прав: %v", err)
            msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Бот не может найти этот чат или он там не администратор.")
            bot.Send(msg)
            return
        }

        // 3. Проверяем статус (administrator или creator)
        if !member.IsAdministrator() && !member.IsCreator() {
            log.Printf("Пользователь %d не является админом в %s", userID, targetChatIDStr)
            msg := tgbotapi.NewMessage(update.Message.Chat.ID, "У вас нет прав администратора в указанном канале.")
            bot.Send(msg)
            return
        }

        // Если проверка пройдена — сохраняем данные и запускаем SSE
        if strings.HasPrefix(targetChatIDStr, "@") {
            gameState.TargetChatIDString = targetChatIDStr
        } else {
            gameState.TargetChatIDInt64, _ = strconv.ParseInt(targetChatIDStr, 10, 64)
        }

        log.Println("Проверка пройдена. Подключение к SSE...")
        listenToSSE(bot, gameID, gameState)


	} else {
		log.Printf("Неверная команда: %s\n", command)
	}
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Ошибка при загрузке .env файла")
	}

	botToken := os.Getenv("BOT_TOKEN")

	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatal(err)
	}

	gameState := &GameState{}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		handleCommands(bot, update, gameState)
	}
}
