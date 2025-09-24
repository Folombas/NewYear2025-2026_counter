package main

import (
	"fmt"
	"time"
)

// showNewYearAnimation показывает новогоднюю анимацию
func showNewYearAnimation(daysLeft int) {
	fmt.Println("🎄 Новогоднее настроение:")
	fmt.Println("───────────────────────")

	if daysLeft > 50 {
		showSnowflakes(5)
		fmt.Println("❄️ Зима приближается...")
	} else if daysLeft > 20 {
		showTreeGrowth(3)
		fmt.Println("🎄 Ёлка начинает наряжаться...")
	} else if daysLeft > 5 {
		showLights(10)
		fmt.Println("💡 Гирлянды зажигаются...")
	} else if daysLeft > 1 {
		showCountdownAnimation(daysLeft)
	} else {
		showFireworksAnimation()
	}
	fmt.Println()
}

// showSnowflakes показывает анимацию снежинок
func showSnowflakes(count int) {
	snowflakes := []string{"❄️", "🌨️", "⛄", "🏔️"}
	for i := 0; i < count; i++ {
		fmt.Printf("%s ", snowflakes[i%len(snowflakes)])
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println()
}

// showTreeGrowth показывает анимацию роста ёлки
func showTreeGrowth(stages int) {
	treeStages := []string{
	 "🎄",
	 "🎄🎄",
	 "🎄🎄🎄",
	 "🎄🎄🎄✨",
	 "🎄🎄🎄✨🎁",
	}

	for i := 0; i < stages && i < len(treeStages); i++ {
		fmt.Printf("\r%s", treeStages[i])
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println()
}

// showLights показывает анимацию гирлянд
func showLights(cycles int) {
	lights := []string{"💡", "✨", "🌟", "🔴", "🟢", "🔵", "🟡"}
	for i := 0; i < cycles; i++ {
		fmt.Printf("\r%s Новогодние огни!", lights[i%len(lights)])
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Println()
}

// showCountdownAnimation показывает анимацию обратного отсчета
func showCountdownAnimation(daysLeft int) {
	fmt.Print("⏳ Обратный отсчет: ")
	for i := daysLeft; i >= 0; i-- {
		if i > 0 {
			fmt.Printf("\r⏳ Осталось %d дней...", i)
		} else {
			fmt.Printf("\r🎉 СЕГОДНЯ НОВЫЙ ГОД! 🎉")
		}

		if i > 0 {
			time.Sleep(800 * time.Millisecond)
		}
	}
	fmt.Println()
}

// showFireworksAnimation показывает анимацию фейерверков
func showFireworksAnimation() {
	fireworks := []string{"🎆", "🎇", "✨", "🌟", "💥", "🔥"}

	fmt.Println("🎆 Московские салюты:")
	for i := 0; i < 15; i++ {
		fmt.Printf("\r%s Фейерверки над Москвой! %s",
			fireworks[i%len(fireworks)],
			fireworks[(i+1)%len(fireworks)])
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println()
}
