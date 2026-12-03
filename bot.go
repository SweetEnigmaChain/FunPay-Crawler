package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath" 
	"regexp"
	"sort"
	"strings"
	"time" 

	"github.com/joho/godotenv"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	 err := godotenv.Load()
	 if err != nil {
		 log.Println("⚠️ .env не найден, работаю с системными переменными")
	 }
 
	 token := os.Getenv("BOT_TOKEN")
	 if token == "" {
		 log.Fatal("❌ BOT_TOKEN не задан. Создай .env или задай переменную окружения")
	 }

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}

	bot.Debug = false
	log.Printf("🤖 Бот запущен: @%s", bot.Self.UserName)

	// Получение уведомлений
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		if !update.Message.IsCommand() {
			handleText(bot, update.Message)
			continue
		}

		// Обрабатываем команды
		switch update.Message.Command() {
		case "start":
			msg := tgbotapi.NewMessage(update.Message.Chat.ID,
				"👋 Привет! Я парсю категории FunPay.\n\n"+
					"Отправь мне URL категории, например:\n"+
					"• https://funpay.com/lots/702/ — Каналы Telegram\n"+
					"• https://funpay.com/lots/3064/ — Подарки Telegram\n\n"+
					"Я соберу лоты и пришлю сводку + JSON-файл.")
			bot.Send(msg)
		case "last":
			handleLast(bot, update.Message)
		case "help":
			msg := tgbotapi.NewMessage(update.Message.Chat.ID,
				"Отправь URL FunPay — я спарсю лоты и пришлю аналитику.")
			bot.Send(msg)
		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID,
				"Неизвестная команда. Попробуй /start")
			bot.Send(msg)
		}
	}
}

// Пытаемся распарсить URL
func handleText(bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {
	text := strings.TrimSpace(msg.Text)

	if !strings.HasPrefix(text, "https://funpay.com/") {
		reply := tgbotapi.NewMessage(msg.Chat.ID,
			"❌ Нужен URL FunPay, например: https://funpay.com/lots/702/")
		bot.Send(reply)
		return
	}

	// Извлекаем ID категории
	reCat := regexp.MustCompile(`/lots/(\d+)/?`)
	m := reCat.FindStringSubmatch(text)
	if len(m) < 2 {
		reply := tgbotapi.NewMessage(msg.Chat.ID,
			"❌ Не удалось извлечь ID категории из URL")
		bot.Send(reply)
		return
	}
	categoryID := m[1]

	// Уведомляем пользователя
	reply := tgbotapi.NewMessage(msg.Chat.ID,
		fmt.Sprintf("⏳ Парсю категорию %s. Это займёт 2-5 минут...", categoryID))
	bot.Send(reply)

	// Запускаем краулер
	cmd := exec.Command("C:\\Users\\Yuzma\\Desktop\\GoCrayler\\grab.exe", "-url="+text)
	out, err := cmd.CombinedOutput()

	if err != nil {
		log.Printf("Ошибка краулера: %v\n%s", err, string(out))
		errMsg := tgbotapi.NewMessage(msg.Chat.ID,
			"❌ Ошибка парсинга. Проверь URL или попробуй позже.")
		bot.Send(errMsg)
		return
	}

	// Извлекаем аналитику из вывода
	output := string(out)
	analytics := extractAnalytics(output)

	if analytics != "" {
		analyticsMsg := tgbotapi.NewMessage(msg.Chat.ID,
			"📊 Аналитика:\n\n"+analytics)
		bot.Send(analyticsMsg)
	}

	// Отправляем JSON-файл
	jsonFile := fmt.Sprintf("lots_%s.json", categoryID)
	if _, err := os.Stat(jsonFile); err == nil {
		doc := tgbotapi.NewDocument(msg.Chat.ID, tgbotapi.FilePath(jsonFile))
		doc.Caption = fmt.Sprintf("📁 lots_%s.json", categoryID)
		bot.Send(doc)
	} else {
		errMsg := tgbotapi.NewMessage(msg.Chat.ID,
			"⚠️ Файл не найден, возможно парсинг не удался")
		bot.Send(errMsg)
	}
}

// Блок аналитики из вывода краулера
func extractAnalytics(output string) string {
	marker := "📊 АНАЛИТИКА ПО КАТЕГОРИИ"
	idx := strings.Index(output, marker)
	if idx == -1 {
		return ""
	}
	analytics := output[idx:]

	// Telegram ограничение 4096 символов
	if len(analytics) > 3500 {
		analytics = analytics[:3500] + "\n\n...(обрезано)"
	}
	return analytics
}

func handleLast(bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {
		// Ищем все файлы lots_*.json в текущей папке
		matches, err := filepath.Glob("lots_*.json")
		if err != nil || len(matches) == 0 {
			reply := tgbotapi.NewMessage(msg.Chat.ID,
				"📭 Нет сохранённых файлов. Сначала спарси какую-нибудь категорию.")
			bot.Send(reply)
			return
		}

		// Сортируем по времени изменения
		type fileInfo struct {
			Path    string
			ModTime time.Time
		}
		var files []fileInfo
		for _, m := range matches {
			info, err := os.Stat(m)
			if err != nil {
				continue
			}
			files = append(files, fileInfo{m, info.ModTime()})
		}
		sort.Slice(files, func(i, j int) bool {
			return files[i].ModTime.After(files[j].ModTime)
		})

		latest := files[0]

		// Отправляем текст с информацией
		age := time.Since(latest.ModTime).Round(time.Minute)
		text := fmt.Sprintf(
			"📁 Последний файл: %s\n🕐 Обновлён: %s назад\n\n"+
				"Отправляю файл...",
			latest.Path, age,
		)
		bot.Send(tgbotapi.NewMessage(msg.Chat.ID, text))

		// Отправляем сам файл
		doc := tgbotapi.NewDocument(msg.Chat.ID, tgbotapi.FilePath(latest.Path))
		doc.Caption = fmt.Sprintf("📁 %s", latest.Path)
		bot.Send(doc)
	}
