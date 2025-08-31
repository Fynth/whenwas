package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ArchiveService struct{}

func NewArchiveService() *ArchiveService {
	return &ArchiveService{}
}

func (s *ArchiveService) GetFirstAppearance(domain string) (*time.Time, error) {
	url := fmt.Sprintf("http://web.archive.org/cdx/search/cdx?url=%s&output=json&limit=1&sort=asc", domain)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка при запросе к archive.org: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка при чтении ответа: %w", err)
	}

	var data [][]string
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("ошибка при парсинге JSON: %w", err)
	}

	if len(data) < 2 {
		return nil, fmt.Errorf("сайт не найден в архиве")
	}

	timestamp := data[1][1]

	t, err := time.Parse("20060102150405", timestamp)
	if err != nil {
		return nil, fmt.Errorf("неверный формат даты: %s", timestamp)
	}

	return &t, nil
}
