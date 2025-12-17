package ui

import (
	"fmt"
	"os"
	"pop3-client/config"
	"pop3-client/services"
	"strconv"
	"strings"
)

type ConsoleUI struct {
	client *services.POP3Client
	config *config.ConnectionConfig
}

func NewConsoleUI() *ConsoleUI {
	return &ConsoleUI{}
}

func (ui *ConsoleUI) Run() {
	fmt.Println("═" + strings.Repeat("═", 58) + "═")
	fmt.Println("                POP3 КЛИЕНТ v2.0")
	fmt.Println("       Лабораторная работа №7")
	fmt.Println("═" + strings.Repeat("═", 58) + "═")
	fmt.Println()

	for {
		ui.showMainMenu()

		var choice string
		fmt.Print("\nВыберите действие (1-4): ")
		fmt.Scanln(&choice)

		switch strings.TrimSpace(choice) {
		case "1":
			ui.configureConnection()
		case "2":
			ui.connectToServer()
		case "3":
			if ui.client != nil && ui.client.IsAuthenticated() {
				ui.mailOperations()
			} else {
				fmt.Println("\n⚠️  Сначала подключитесь к серверу!")
			}
		case "4":
			ui.disconnect()
			fmt.Println("\n👋 До свидания!")
			os.Exit(0)
		default:
			fmt.Println("\n❌ Неверный выбор. Попробуйте снова.")
		}
	}
}

func (ui *ConsoleUI) showMainMenu() {
	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("ГЛАВНОЕ МЕНЮ")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("1. Настроить подключение")
	fmt.Println("2. Подключиться к серверу")

	if ui.client != nil && ui.client.IsAuthenticated() {
		fmt.Println("3. 📨 Работа с почтой (подключено)")
	} else {
		fmt.Println("3. Работа с почтой")
	}

	fmt.Println("4. Выход")
}

func (ui *ConsoleUI) configureConnection() {
	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("НАСТРОЙКА ПОДКЛЮЧЕНИЯ")
	fmt.Println(strings.Repeat("─", 60))

	fmt.Print("Сервер (например: pop.mail.ru): ")
	var server string
	fmt.Scanln(&server)

	fmt.Print("Порт (110 для POP3, 995 для POP3S): ")
	var portStr string
	fmt.Scanln(&portStr)

	fmt.Print("Использовать SSL? (y/n): ")
	var useSSLStr string
	fmt.Scanln(&useSSLStr)

	fmt.Print("Имя пользователя (email): ")
	var username string
	fmt.Scanln(&username)

	fmt.Print("Пароль: ")
	var password string
	fmt.Scanln(&password)

	port, err := strconv.Atoi(portStr)
	if err != nil {
		if strings.ToLower(useSSLStr) == "y" {
			port = 995
		} else {
			port = 110
		}
	}

	ui.config = config.NewConfig(
		server,
		port,
		strings.ToLower(useSSLStr) == "y",
		username,
		password,
	)

	if err := ui.config.Validate(); err != nil {
		fmt.Printf("\n❌ Ошибка в конфигурации: %v\n", err)
		ui.config = nil
	} else {
		fmt.Printf("\n✅ Конфигурация сохранена: %s\n", ui.config)
	}
}

func (ui *ConsoleUI) connectToServer() {
	if ui.config == nil {
		fmt.Println("\n⚠️  Сначала настройте подключение!")
		return
	}

	fmt.Printf("\n🔗 Подключаемся к %s...\n", ui.config)

	ui.client = services.NewPOP3Client(ui.config)

	if err := ui.client.Connect(); err != nil {
		fmt.Printf("\n❌ Ошибка подключения: %v\n", err)
		ui.client = nil
		return
	}

	if err := ui.client.Authenticate(); err != nil {
		fmt.Printf("\n❌ Ошибка авторизации: %v\n", err)
		ui.client = nil
		return
	}

	fmt.Println("\n✅ Подключение успешно установлено!")
}

func (ui *ConsoleUI) disconnect() {
	if ui.client != nil {
		ui.client.Quit()
		ui.client = nil
		fmt.Println("\n📴 Соединение закрыто")
	}
}

func (ui *ConsoleUI) mailOperations() {
	for {
		fmt.Println("\n" + strings.Repeat("─", 60))
		fmt.Println("📨 ОПЕРАЦИИ С ПОЧТОЙ")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Println("1. 📊 Статистика ящика (STAT)")
		fmt.Println("2. 📋 Список сообщений (LIST)")
		fmt.Println("3. 📥 Получить сообщение (RETR)")
		fmt.Println("4. 🗑️  Пометить для удаления (DELE)")
		fmt.Println("5. ↩️  Сбросить метки удаления (RSET)")
		fmt.Println("6. 📡 Проверить соединение (NOOP)")
		fmt.Println("7. ← Назад в главное меню")

		var choice string
		fmt.Print("\nВыберите операцию (1-7): ")
		fmt.Scanln(&choice)

		switch strings.TrimSpace(choice) {
		case "1":
			ui.showStatistics()
		case "2":
			ui.listMessages()
		case "3":
			ui.retrieveMessage()
		case "4":
			ui.deleteMessage()
		case "5":
			ui.resetDeleted()
		case "6":
			ui.noop()
		case "7":
			return
		default:
			fmt.Println("\n❌ Неверный выбор. Попробуйте снова.")
		}
	}
}

func (ui *ConsoleUI) showStatistics() {
	fmt.Println("\n📊 Запрашиваем статистику...")
	count, size, err := ui.client.GetStatistics()
	if err != nil {
		fmt.Printf("\n❌ Ошибка: %v\n", err)
		return
	}
	fmt.Printf("\n✅ Статистика ящика:\n")
	fmt.Printf("   Сообщений: %d\n", count)
	fmt.Printf("   Общий размер: %d байт (%.2f МБ)\n",
		size, float64(size)/(1024*1024))
}

func (ui *ConsoleUI) listMessages() {
	fmt.Print("\nВведите номер сообщения (0 для всех): ")
	var numStr string
	fmt.Scanln(&numStr)

	num, err := strconv.Atoi(strings.TrimSpace(numStr))
	if err != nil {
		fmt.Println("\n❌ Некорректный номер")
		return
	}

	fmt.Println("\n📋 Запрашиваем список сообщений...")
	messages, err := ui.client.ListMessages(num)
	if err != nil {
		fmt.Printf("\n❌ Ошибка: %v\n", err)
		return
	}

	if num > 0 {
		if size, exists := messages[num]; exists {
			fmt.Printf("\n✅ Сообщение %d: %d байт\n", num, size)
		} else {
			fmt.Printf("\n⚠️  Сообщение %d не найдено\n", num)
		}
	} else {
		if len(messages) == 0 {
			fmt.Println("\n📭 Почтовый ящик пуст")
		} else {
			fmt.Printf("\n✅ Найдено %d сообщений:\n", len(messages))
			for id, size := range messages {
				fmt.Printf("   %3d: %8d байт\n", id, size)
			}
		}
	}
}

func (ui *ConsoleUI) retrieveMessage() {
	fmt.Print("\nВведите номер сообщения для загрузки: ")
	var numStr string
	fmt.Scanln(&numStr)

	num, err := strconv.Atoi(strings.TrimSpace(numStr))
	if err != nil {
		fmt.Println("\n❌ Некорректный номер")
		return
	}

	fmt.Printf("\n📥 Загружаем сообщение %d...\n", num)
	email, err := ui.client.RetrieveMessage(num)
	if err != nil {
		fmt.Printf("\n❌ Ошибка: %v\n", err)
		return
	}

	fmt.Println("\n" + strings.Repeat("═", 60))
	fmt.Println("📧 ПИСЬМО УСПЕШНО ЗАГРУЖЕНО")
	fmt.Println(strings.Repeat("═", 60))
	fmt.Println(email.String())
	fmt.Println()

	if email.Subject != "" && !strings.HasPrefix(email.Subject, "=?") {
		fmt.Printf("Тема: %s\n", email.Subject)
	}

	if len(email.BodyText) > 0 {
		fmt.Println("\n📄 Содержимое письма:")
		fmt.Println(strings.Repeat("─", 60))

		bodyPreview := email.BodyText
		if len(bodyPreview) > 500 {
			bodyPreview = bodyPreview[:500] + "..."
		}
		fmt.Println(bodyPreview)
	}

	fmt.Println(strings.Repeat("═", 60))
}

func (ui *ConsoleUI) deleteMessage() {
	fmt.Print("\nВведите номер сообщения для удаления: ")
	var numStr string
	fmt.Scanln(&numStr)

	num, err := strconv.Atoi(strings.TrimSpace(numStr))
	if err != nil {
		fmt.Println("\n❌ Некорректный номер")
		return
	}

	fmt.Printf("\n🗑️  Помечаем сообщение %d для удаления...\n", num)

	if err := ui.client.DeleteMessage(num); err != nil {
		fmt.Printf("\n❌ Ошибка: %v\n", err)
	}
}

func (ui *ConsoleUI) resetDeleted() {
	fmt.Println("\n↩️  Сбрасываем метки удаления...")
	if err := ui.client.ResetDeleted(); err != nil {
		fmt.Printf("\n❌ Ошибка: %v\n", err)
	}
}

func (ui *ConsoleUI) noop() {
	fmt.Println("\n📡 Проверяем соединение...")
	if err := ui.client.Noop(); err != nil {
		fmt.Printf("\n❌ Ошибка: %v\n", err)
	}
}
