package main

import (
	"fmt"
	"time"
)

// formatDate красиво форматирует дату на русском
func formatDate(date time.Time) string {
	months := []string{
		"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "нoября", "декабря",
	}

	weekdays := []string{
		"воскресенье", "понедельник", "вторник", "среда",
		"четверг", "пятница", "суббота",
	}

	return fmt.Sprintf("%d %s %d года, %s",
		date.Day(),
		months[date.Month()-1],
		date.Year(),
		weekdays[date.Weekday()])
}

// getSeasonEmoji возвращает эмодзи для текущего сезона
func getSeasonEmoji(month time.Month) string {
	switch {
	case month == time.December || month <= time.February:
		return "❄️"
	case month >= time.March && month <= time.May:
		return "🌷"
	case month >= time.June && month <= time.August:
		return "☀️"
	case month >= time.September && month <= time.November:
		return "🍁"
	default:
		return "📅"
	}
}

// getMoscowTime возвращает текущее время в Москве
func getMoscowTime() string {
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		return time.Now().Format("15:04:05")
	}
	return time.Now().In(moscow).Format("15:04:05")
}

// showProgressBar показывает прогресс-бар года
func showProgressBar(progress float64) {
	width := 30
	filled := int(progress / 100 * float64(width))

	fmt.Print("[")
	for i := 0; i < width; i++ {
		if i < filled {
			fmt.Print("█")
		} else {
			fmt.Print("░")
		}
	}
	fmt.Printf("] %.1f%%\n", progress)
}
