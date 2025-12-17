package services

import (
	"fmt"
	"os"
	"path/filepath"
)

// FileStorage управляет сохранением файлов
type FileStorage struct {
	baseDir string
}

// NewFileStorage создает новое хранилище
func NewFileStorage(baseDir string) *FileStorage {
	// Создаем базовую директорию
	os.MkdirAll(baseDir, 0755)

	return &FileStorage{
		baseDir: baseDir,
	}
}

// SaveEmail сохраняет письмо
func (fs *FileStorage) SaveEmail(messageNum int, bodyText, bodyHTML string) (map[string]string, error) {
	result := make(map[string]string)

	// Создаем директорию для письма
	emailDir := filepath.Join(fs.baseDir, fmt.Sprintf("message_%d", messageNum))
	if err := os.MkdirAll(emailDir, 0755); err != nil {
		return result, fmt.Errorf("не удалось создать директорию: %w", err)
	}

	// Сохраняем текстовое тело
	if bodyText != "" {
		textPath := filepath.Join(emailDir, "body.txt")
		if err := os.WriteFile(textPath, []byte(bodyText), 0644); err != nil {
			return result, fmt.Errorf("не удалось сохранить текст: %w", err)
		}
		result["body_text"] = textPath
	}

	// Сохраняем HTML тело
	if bodyHTML != "" {
		htmlPath := filepath.Join(emailDir, "body.html")
		if err := os.WriteFile(htmlPath, []byte(bodyHTML), 0644); err != nil {
			return result, fmt.Errorf("не удалось сохранить HTML: %w", err)
		}
		result["body_html"] = htmlPath
	}

	return result, nil
}

// SaveAttachment сохраняет вложение
func (fs *FileStorage) SaveAttachment(messageNum int, filename string, data []byte) (string, error) {
	// Создаем директорию для вложений
	attachmentsDir := filepath.Join(fs.baseDir, fmt.Sprintf("message_%d", messageNum), "attachments")
	if err := os.MkdirAll(attachmentsDir, 0755); err != nil {
		return "", fmt.Errorf("не удалось создать директорию для вложений: %w", err)
	}

	// Сохраняем файл
	filePath := filepath.Join(attachmentsDir, filename)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", fmt.Errorf("не удалось сохранить файл: %w", err)
	}

	return filePath, nil
}

// GetSavedMessages возвращает список сохраненных сообщений
func (fs *FileStorage) GetSavedMessages() ([]int, error) {
	var messages []int

	entries, err := os.ReadDir(fs.baseDir)
	if err != nil {
		return messages, err
	}

	for _, entry := range entries {
		if entry.IsDir() && len(entry.Name()) > 8 && entry.Name()[:8] == "message_" {
			var id int
			_, err := fmt.Sscanf(entry.Name(), "message_%d", &id)
			if err == nil {
				messages = append(messages, id)
			}
		}
	}

	return messages, nil
}
