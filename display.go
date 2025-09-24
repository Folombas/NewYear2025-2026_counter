package main

import (
	"fmt"
	"time"
)

// showCountdown отображает основной отсчет
func showCountdown(now time.Time, newYear2026 time.Time, daysLeft int) {
	fmt.Printf("📅 Сегодня: %s\n", formatDate(now))
	fmt.Printf("🎊 Новый год: %s\n", formatDate(newYear2026))
	fmt.Println()

	// Анимация обратного отсчета
	fmt.Print("🔄 Подсчет времени до Нового года ")
	for i := 0; i < 3; i++ {
		fmt.Print(".")
		time.Sleep(400 * time.Millisecond)
	}
	fmt.Println()
	fmt.Println()

	// Основное сообщение
	if daysLeft > 0 {
		fmt.Printf("🎉 До Нового Года 2026 осталось %d дней! 🎉\n", daysLeft)
	} else {
		fmt.Printf("🎊 Ура! Сегодня Новый Год! 🎊\n")
	}
	fmt.Println()
}

// showNewYearCelebration показывает праздничное сообщение если Новый год наступил
func showNewYearCelebration(now time.Time) {
	fmt.Println("🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊")
	fmt.Printf("   🥳 НОВЫЙ ГОД %d УЖЕ НАСТУПИЛ! 🥳\n", now.Year())
	fmt.Println("   Пусть этот год будет полон счастья! ✨")
	fmt.Println("🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊🎊")
	fmt.Println()

	showFireworksAnimation()
}

// showNewYearToday показывает сообщение если сегодня Новый год
func showNewYearToday(now time.Time) {
	fmt.Println("🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇")
	fmt.Printf("   🥳 С НОВЫМ %d ГОДОМ! 🥳\n", now.Year())
	fmt.Println("   🎉 Поздравляю с наступлением Нового Года! 🎉")
	fmt.Println("🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇🎇")
	fmt.Println()

	fmt.Println("🇷🇺 В Москве начинается праздник!")
	fmt.Println("🎆 Запускаем салюты и фейерверки!")
	fmt.Println("🍾 Открываем шампанское!")
	fmt.Println("🥗 Угощаемся вкусными салатами!")
	fmt.Println()

	showFireworksAnimation()
}

// showAdditionalInfo показывает дополнительную информацию
func showAdditionalInfo(now time.Time, newYear2026 time.Time, daysLeft int) {
	detailedTime := calculateDetailedTime(now, newYear2026)
	seasonInfo := getSeasonInfo(now)
	progress := getNewYearProgress(now)

	fmt.Println("📊 Подробная информация:")
	fmt.Println("───────────────────────")
	fmt.Printf("⏳ До Нового года: %d дней, %d часов, %d минут\n",
		detailedTime["days"], detailedTime["hours"], detailedTime["minutes"])
	fmt.Printf("🌍 Текущий сезон: %s %s\n", seasonInfo["emoji"], seasonInfo["name"])
	fmt.Printf("📈 Прогресс года: %.1f%% завершено\n", progress)
	fmt.Printf("🍂 Осталось пройти: %.1f%% года\n", 100-progress)
	fmt.Println()

	// Информация о московских традициях
	showMoscowTraditions(daysLeft)

	// Советы по подготовке
	showPreparationTips(daysLeft)
}

// showMoscowTraditions показывает московские новогодние традиции
func showMoscowTraditions(daysLeft int) {
	fmt.Println("🇷🇺 Московские новогодние традиции:")
	fmt.Println("──────────────────────────────────")

	traditions := []string{
		"🎄 Установка ёлки c гирляндами",
		"⛸️ Каток в Парке Горького",
		"🎁 Покупка подарков в ГУМе",
		"🍴 Приготовление оливье и селёдки под шубой",
		"📺 Просмотр «Иронии судьбы» по телевизору",
		"🎆 Салюты в 00:00 над Москвой-рекой",
		"🥂 Бой курантов и загадывание желаний",
	}

	for i, tradition := range traditions {
		fmt.Printf("%d. %s\n", i+1, tradition)
	}
	fmt.Println()
}

// showPreparationTips показывает советы по подготовке
func showPreparationTips(daysLeft int) {
	fmt.Println("💡 Советы по подготовке к Новому году:")
	fmt.Println("─────────────────────────────────────")

	if daysLeft > 30 {
		fmt.Println("📋 Составьте список дел и подарков")
		fmt.Println("🛍️ Начните покупать подарки заранее")
		fmt.Println("🎄 Подумайте о новогоднем украшении дома")
	} else if daysLeft > 7 {
		fmt.Println("🎁 Завершите покупку подарков")
		fmt.Println("🍲 Составьте новогоднее меню")
		fmt.Println("👗 Подготовьте праздничную одежду")
	} else if daysLeft > 1 {
		fmt.Println("🥗 Начните готовить салаты")
		fmt.Println("🍾 Купите шампанское и напитки")
		fmt.Println("🎊 Украсьте дом и ёлку")
	} else {
		fmt.Println("🎉 Наслаждайтесь праздником!")
		fmt.Println("✨ Загадайте желание под бой курантов")
		fmt.Println("🥳 Веселитесь и отдыхайте!")
	}
	fmt.Println()
}
