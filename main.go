package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("🎄 Новогодний Счётчик 2025-2026 для айтишника Гоши! 🎅")
	fmt.Println("===========================================")
	fmt.Println()

	// Новый год 2026 - 1 января 2026 года, 00:00
	newYear2026 := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)

	// Текущая дата
	now := time.Now()

	// Проверяем, не наступил ли уже Новый год?
	if now.After(newYear2026) {
		showNewYearCelebration(now)
		os.Exit(0)
	}

	// Проверяем, не сегодня ли Новый год?
	if isTodayNewYear(now, newYear2026) {
		showNewYearToday(now)
		os.Exit(0)
	}

	// Считаем дни до Нового года
	daysLeft := calculateDaysLeft(now, newYear2026)

	// Показываем результат
	showCountdown(now, newYear2026, daysLeft)

	// Дополнительная информация
	showAdditionalInfo(now, newYear2026, daysLeft)

	// Новогодняя анимация
	showNewYearAnimation(daysLeft)
}

func isTodayNewYear(now time.Time, newYear time.Time) bool {
	return now.Year() == newYear.Year() &&
	       now.Month() == newYear.Month() &&
	       now.Day() == newYear.Day()
}
