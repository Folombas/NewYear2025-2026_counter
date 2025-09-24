package main

import (
	"time"
)

// calculateDaysLeft вычисляет количество дней до Нового года
func calculateDaysLeft(now time.Time, newYear2026 time.Time) int {
	// Если Новый год уже прошел, считаем до следующего года
	if now.After(newYear2026) {
		newYear2027 := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.Local)
		days := int(newYear2027.Sub(now).Hours() / 24)
		return days
	}

	days := int(newYear2026.Sub(now).Hours() / 24)
	return days
}

// calculateDetailedTime вычисляет подробное время до Нового года
func calculateDetailedTime(now time.Time, newYear time.Time) map[string]int {
	duration := newYear.Sub(now)

	days := int(duration.Hours() / 24)
	hours := int(duration.Hours()) % 24
	minutes := int(duration.Minutes()) % 60
	seconds := int(duration.Seconds()) % 60

	return map[string]int{
		"days":    days,
		"hours":   hours,
		"minutes": minutes,
		"seconds": seconds,
	}
}

// getNewYearProgress вычисляет прогресс года
func getNewYearProgress(now time.Time) float64 {
	startOfYear := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, time.Local)
	endOfYear := time.Date(now.Year(), time.December, 31, 23, 59, 59, 0, time.Local)

	totalSeconds := endOfYear.Sub(startOfYear).Seconds()
	passedSeconds := now.Sub(startOfYear).Seconds()

	return (passedSeconds / totalSeconds) * 100
}

// getSeasonInfo возвращает информацию о текущем сезоне
func getSeasonInfo(now time.Time) map[string]string {
	month := now.Month()

	seasons := map[string]string{
		"зима": "❄️ Декабрь-Февраль: Снег, мороз, подготовка к Новому году",
		"весна": "🌷 Март-Май: Таяние снега, первые цветы",
		"лето": "☀️ Июнь-Август: Тепло, отпуска, ягоды",
		"осень": "🍁 Сентябрь-Ноябрь: Листопад, подготовка к зиме",
	}

	var currentSeason string
	switch {
	case month >= time.December || month <= time.February:
		currentSeason = "зима"
	case month >= time.March && month <= time.May:
		currentSeason = "весна"
	case month >= time.June && month <= time.August:
		currentSeason = "лето"
	case month >= time.September && month <= time.November:
		currentSeason = "осень"
	}

	return map[string]string{
		"name":        currentSeason,
		"description": seasons[currentSeason],
		"emoji":       getSeasonEmoji(month),
	}
}
