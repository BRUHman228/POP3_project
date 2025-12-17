package services

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"pop3-client/config"
	"pop3-client/models"
	"strconv"
	"strings"
	"time"
)

type POP3Client struct {
	config          *config.ConnectionConfig
	conn            net.Conn
	reader          *bufio.Reader
	writer          *bufio.Writer
	isConnected     bool
	isAuthenticated bool
}

func NewPOP3Client(cfg *config.ConnectionConfig) *POP3Client {
	return &POP3Client{
		config: cfg,
	}
}

func (c *POP3Client) Connect() error {
	var conn net.Conn
	var err error

	address := c.config.GetAddress()

	if c.config.UseSSL {
		conn, err = tls.Dial("tcp", address, &tls.Config{
			InsecureSkipVerify: true,
			ServerName:         c.config.Server,
		})
	} else {
		conn, err = net.DialTimeout("tcp", address, 10*time.Second)
	}

	if err != nil {
		return fmt.Errorf("не удалось подключиться к %s: %w", address, err)
	}

	c.conn = conn
	c.reader = bufio.NewReader(conn)
	c.writer = bufio.NewWriter(conn)
	c.isConnected = true

	response, err := c.readResponse()
	if err != nil {
		c.conn.Close()
		c.isConnected = false
		return err
	}

	fmt.Printf("✓ Подключено к %s\n", c.config)
	fmt.Printf("  Ответ сервера: %s\n", response)

	return nil
}

func (c *POP3Client) Authenticate() error {
	if !c.isConnected {
		return fmt.Errorf("нет соединения с сервером")
	}

	if err := c.sendCommand(fmt.Sprintf("USER %s", c.config.Username)); err != nil {
		return fmt.Errorf("ошибка USER: %w", err)
	}

	response, err := c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return fmt.Errorf("ошибка USER: %s", response)
	}

	if err := c.sendCommand(fmt.Sprintf("PASS %s", c.config.Password)); err != nil {
		return fmt.Errorf("ошибка PASS: %w", err)
	}

	response, err = c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return fmt.Errorf("ошибка авторизации: %s", response)
	}

	c.isAuthenticated = true
	fmt.Printf("✓ Успешный вход для %s\n", c.config.Username)

	return nil
}

func (c *POP3Client) GetStatistics() (int, int64, error) {
	if err := c.checkAuth(); err != nil {
		return 0, 0, err
	}

	if err := c.sendCommand("STAT"); err != nil {
		return 0, 0, fmt.Errorf("ошибка STAT: %w", err)
	}

	response, err := c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return 0, 0, fmt.Errorf("ошибка STAT: %s", response)
	}

	parts := strings.Fields(response)
	if len(parts) < 3 {
		return 0, 0, fmt.Errorf("неверный формат ответа STAT: %s", response)
	}

	count, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга количества: %w", err)
	}

	size, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга размера: %w", err)
	}

	return count, size, nil
}

func (c *POP3Client) ListMessages(messageNum int) (map[int]int64, error) {
	if err := c.checkAuth(); err != nil {
		return nil, err
	}

	command := "LIST"
	if messageNum > 0 {
		command = fmt.Sprintf("LIST %d", messageNum)
	}

	if err := c.sendCommand(command); err != nil {
		return nil, fmt.Errorf("ошибка LIST: %w", err)
	}

	response, err := c.readResponse()
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа LIST: %w", err)
	}

	if !strings.HasPrefix(response, "+OK") {
		return nil, fmt.Errorf("ошибка LIST: %s", response)
	}

	messages := make(map[int]int64)

	if messageNum > 0 {
		parts := strings.Fields(response)
		if len(parts) >= 3 {
			size, _ := strconv.ParseInt(parts[2], 10, 64)
			messages[messageNum] = size
		}
	} else {
		fmt.Println("📋 Список сообщений:")

		for {
			line, err := c.reader.ReadString('\n')
			if err != nil {
				return nil, fmt.Errorf("ошибка чтения списка: %w", err)
			}

			line = strings.TrimSpace(line)

			if line == "." {
				break
			}

			line = strings.TrimPrefix(line, ".")

			parts := strings.Fields(line)
			if len(parts) >= 2 {
				id, err1 := strconv.Atoi(parts[0])
				size, err2 := strconv.ParseInt(parts[1], 10, 64)

				if err1 == nil && err2 == nil {
					messages[id] = size
					fmt.Printf("  %d: %d байт\n", id, size)
				}
			}
		}
	}

	return messages, nil
}

func (c *POP3Client) RetrieveMessage(messageNum int) (*models.Email, error) {
	if err := c.checkAuth(); err != nil {
		return nil, err
	}

	messages, err := c.ListMessages(messageNum)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить информацию: %w", err)
	}

	size, exists := messages[messageNum]
	if !exists {
		return nil, fmt.Errorf("сообщение %d не найдено", messageNum)
	}

	if err := c.sendCommand(fmt.Sprintf("RETR %d", messageNum)); err != nil {
		return nil, fmt.Errorf("ошибка RETR: %w", err)
	}

	response, err := c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return nil, fmt.Errorf("ошибка RETR: %s", response)
	}

	var messageLines []string
	for {
		line, err := c.reader.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("ошибка чтения сообщения: %w", err)
		}

		trimmedLine := strings.TrimRight(line, "\r\n")

		if trimmedLine == "." {
			break
		}

		trimmedLine = strings.TrimPrefix(trimmedLine, ".")

		messageLines = append(messageLines, trimmedLine)
	}

	fullMessage := strings.Join(messageLines, "\r\n")

	parser := NewEmailParser()
	email, err := parser.Parse(fullMessage, messageNum, size)
	if err != nil {
		basicEmail := models.NewEmail(messageNum, "", "", fmt.Sprintf("Сообщение %d", messageNum), size)
		basicEmail.BodyText = fullMessage
		return basicEmail, nil
	}

	return email, nil
}

func (c *POP3Client) DeleteMessage(messageNum int) error {
	if err := c.checkAuth(); err != nil {
		return err
	}

	if err := c.sendCommand(fmt.Sprintf("DELE %d", messageNum)); err != nil {
		return fmt.Errorf("ошибка DELE: %w", err)
	}

	response, err := c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return fmt.Errorf("ошибка DELE: %s", response)
	}

	fmt.Printf("✓ Сообщение %d помечено для удаления\n", messageNum)
	fmt.Println("  Примечание: письмо будет удалено после команды QUIT")

	return nil
}

func (c *POP3Client) ResetDeleted() error {
	if err := c.checkAuth(); err != nil {
		return err
	}

	if err := c.sendCommand("RSET"); err != nil {
		return fmt.Errorf("ошибка RSET: %w", err)
	}

	response, err := c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return fmt.Errorf("ошибка RSET: %s", response)
	}

	fmt.Println("✓ Все метки удаления сброшены")

	return nil
}

func (c *POP3Client) Noop() error {
	if err := c.checkAuth(); err != nil {
		return err
	}

	if err := c.sendCommand("NOOP"); err != nil {
		return fmt.Errorf("ошибка NOOP: %w", err)
	}

	response, err := c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return fmt.Errorf("ошибка NOOP: %s", response)
	}

	fmt.Println("✓ Соединение активно (NOOP выполнен)")

	return nil
}

// ДОБАВЬТЕ ЭТОТ МЕТОД!
func (c *POP3Client) GetMessageHeader(messageNum, lines int) (string, error) {
	if err := c.checkAuth(); err != nil {
		return "", err
	}

	if err := c.sendCommand(fmt.Sprintf("TOP %d %d", messageNum, lines)); err != nil {
		return "", fmt.Errorf("ошибка TOP: %w", err)
	}

	response, err := c.readResponse()
	if err != nil || !strings.HasPrefix(response, "+OK") {
		return "", fmt.Errorf("ошибка TOP: %s", response)
	}

	var headerLines []string
	for {
		line, err := c.reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("ошибка чтения заголовка: %w", err)
		}

		trimmedLine := strings.TrimRight(line, "\r\n")
		if trimmedLine == "." {
			break
		}

		trimmedLine = strings.TrimPrefix(trimmedLine, ".")

		headerLines = append(headerLines, trimmedLine)
	}

	return strings.Join(headerLines, "\n"), nil
}

func (c *POP3Client) Quit() error {
	if !c.isConnected {
		return nil
	}

	if err := c.sendCommand("QUIT"); err != nil {
		return fmt.Errorf("ошибка QUIT: %w", err)
	}

	response, _ := c.readResponse()
	fmt.Printf("✓ Выход: %s\n", response)

	c.conn.Close()
	c.isConnected = false
	c.isAuthenticated = false

	return nil
}

func (c *POP3Client) sendCommand(command string) error {
	if !c.isConnected {
		return fmt.Errorf("нет соединения")
	}

	fullCommand := command + "\r\n"

	if _, err := c.writer.WriteString(fullCommand); err != nil {
		return fmt.Errorf("ошибка отправки: %w", err)
	}

	if err := c.writer.Flush(); err != nil {
		return fmt.Errorf("ошибка отправки: %w", err)
	}

	time.Sleep(50 * time.Millisecond)
	return nil
}

func (c *POP3Client) readResponse() (string, error) {
	if !c.isConnected {
		return "", fmt.Errorf("нет соединения")
	}

	response, err := c.reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("ошибка чтения: %w", err)
	}

	return strings.TrimSpace(response), nil
}

func (c *POP3Client) checkAuth() error {
	if !c.isConnected {
		return fmt.Errorf("нет соединения с сервером")
	}
	if !c.isAuthenticated {
		return fmt.Errorf("требуется авторизация")
	}
	return nil
}

func (c *POP3Client) IsAuthenticated() bool {
	return c.isAuthenticated
}

func (c *POP3Client) IsConnected() bool {
	return c.isConnected
}
