package services

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"pop3-client/models"
	"strings"
)

type EmailParser struct{}

func NewEmailParser() *EmailParser {
	return &EmailParser{}
}

func (p *EmailParser) Parse(rawMessage string, messageNum int, size int64) (*models.Email, error) {
	msg, err := mail.ReadMessage(strings.NewReader(rawMessage))
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга письма: %w", err)
	}

	from := msg.Header.Get("From")
	to := msg.Header.Get("To")
	subject := msg.Header.Get("Subject")

	decodedSubject, _ := decodeHeader(subject)

	email := models.NewEmail(messageNum, from, to, decodedSubject, size)

	bodyBytes, err := io.ReadAll(msg.Body)
	if err != nil {
		return email, nil
	}

	body := string(bodyBytes)
	transferEncoding := msg.Header.Get("Content-Transfer-Encoding")

	decodedBody, err := decodeBody(body, transferEncoding)
	if err == nil {
		email.BodyText = decodedBody
	} else {
		email.BodyText = body
	}

	return email, nil
}

func decodeHeader(header string) (string, error) {
	dec := new(mime.WordDecoder)
	decoded, err := dec.DecodeHeader(header)
	if err != nil {
		return header, err
	}
	return decoded, nil
}

func decodeBody(body, encoding string) (string, error) {
	encoding = strings.ToLower(encoding)

	switch encoding {
	case "quoted-printable":
		qpReader := quotedprintable.NewReader(strings.NewReader(body))
		decodedBytes, err := io.ReadAll(qpReader)
		if err != nil {
			return body, err
		}
		return string(decodedBytes), nil

	case "base64":
		cleanBody := strings.ReplaceAll(body, "\n", "")
		cleanBody = strings.ReplaceAll(cleanBody, "\r", "")
		cleanBody = strings.ReplaceAll(cleanBody, " ", "")

		decodedBytes, err := base64.StdEncoding.DecodeString(cleanBody)
		if err != nil {
			decodedBytes, err = base64.URLEncoding.DecodeString(cleanBody)
			if err != nil {
				return body, err
			}
		}
		return string(decodedBytes), nil

	case "7bit", "8bit", "binary", "":
		return body, nil

	default:
		return body, fmt.Errorf("неподдерживаемая кодировка: %s", encoding)
	}
}
