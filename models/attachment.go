package models

import (
	"fmt"
	"os"
	"path/filepath"
)

// Attachment представляет вложение письма
type Attachment struct {
	FileName    string
	ContentType string
	Size        int64
	Data        []byte
}

// Save сохраняет вложение в указанную директорию
func (a *Attachment) Save(directory string) (string, error) {
	// Создаем директорию, если её нет
	if err := os.MkdirAll(directory, 0755); err != nil {
		return "", fmt.Errorf("не удалось создать директорию: %w", err)
	}

	// Полный путь к файлу
	filePath := filepath.Join(directory, a.FileName)

	// Сохраняем файл
	if err := os.WriteFile(filePath, a.Data, 0644); err != nil {
		return "", fmt.Errorf("не удалось сохранить файл: %w", err)
	}

	return filePath, nil
}

// String возвращает строковое представление вложения
func (a *Attachment) String() string {
	return fmt.Sprintf("%s (%d байт, %s)",
		a.FileName, a.Size, a.ContentType)
}
