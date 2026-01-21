package main

import (
	"fmt"
	"github.com/briandowns/spinner"
	"math/rand"
	"time"
)

func main() {
	startSpiner()
	askReplay()
}

func startSpiner() {
	fmt.Println("🎮 Подготовка игры 'Угадай число'... 🎮")
	customSpinner := []string{"🎲", "🎯", "🔢", "💡", "🤔", "🎉", "🔥", "⭐"}
	s := spinner.New(customSpinner, 200*time.Millisecond)
	s.Color("cyan")
	s.Prefix = "Загрузка: "
	s.Suffix = " | Пожалуйста, подождите..."
	s.Start()
	time.Sleep(6 * time.Second)
	s.Stop()
	fmt.Println("Готово! 🎉")
}

func showMenu() int {
	fmt.Print("Добро пожаловать в игру 'Угадай число'!\n")
	fmt.Println("Выберите уровень сложности:")
	fmt.Println("1. Легкий (10 попыток)")
	fmt.Println("2. Средний (7 попыток)")
	fmt.Println("3. Сложный (5 попыток)")
	fmt.Print("Введите номер уровня сложности (1-3): ")

	var choice int
	fmt.Scanln(&choice)
	for choice < 1 || choice > 3 {
		fmt.Print("Введите номер уровня сложности (1-3): ")
		fmt.Scanln(&choice)
	}
	return choice
}

func chooseDifficulty(difficulty int) int {
	var diff int

	switch difficulty {
	case 1:
		fmt.Println("Уровень 1 ----> 10 попыток")
		diff = 10
	case 2:
		fmt.Println("Уровень 2 ----> 7 попыток")
		diff = 7
	case 3:
		fmt.Println("Уровень 3 ----> 5 попыток")
		diff = 5
	default:
		fmt.Println("Выберите коректный уровень!!!")
		diff = 0
	}
	return diff
}

func playGame(attempts int) {
	targetNumber := generateNumber()
	countAttampts := 1
	for attempts > 0 {
		guess := readGuess()
		if checkGuess(guess, targetNumber) {
			fmt.Printf("Вы выиграли в %d попытку !!!\n\n\n", countAttampts)
			return
		}
		attempts--
		countAttampts += 1
		fmt.Printf("Осталось  %d попыток!!!\n", attempts)
		if attempts == 0 {
			fmt.Println("Вы проиграли!😢")
			fmt.Printf("Угаданой число был: %d \n\n\n", targetNumber)
		}
	}
}

func generateNumber() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(100) + 1
}

func readGuess() int {
	var guess int
	fmt.Print("Введите ваше предположение: ")
	fmt.Scanln(&guess)
	return guess
}

func checkGuess(guess, targetNumber int) bool {
	if guess == targetNumber {
		fmt.Print("🎉 Поздравляем! Вы угадали число!\n")
		return true
	} else if guess < targetNumber {
		fmt.Println("📈 Число больше вашего предположения.")
	} else {
		fmt.Println("📉 Число меньше вашего предположения.")
	}
	return false
}

func askReplay() {
	for {
		diffMenu := showMenu()
		attampts := chooseDifficulty(diffMenu)
		playGame(attampts)
	}
}
