package main

import (
	"fmt"

	"math/rand"

	"time"
)

func init() {

	rand.Seed(time.Now().UnixNano())

}

func GetComputerMove() string {

	moves := []string{"камень", "ножницы", "бумага"}
	randomIndex := rand.Intn(len(moves))
	return moves[randomIndex]

}

func DetermineWinner(playerMove, computerMove string) string {
	if playerMove == computerMove {

		return "Ничья"

	}

	if (playerMove == "камень" && computerMove == "ножницы") ||
		(playerMove == "ножницы" && computerMove == "бумага") ||
		(playerMove == "бумага" && computerMove == "камень") {
		return "Игрок победил!"
	}
	return "Компьютер победил!"
}

func main() {

	fmt.Println("Добро пожаловать в игру 'Камень, Ножницы, Бумага'!")

	fmt.Println("Введите 'выход' или 'q' для завершения.")

	var playerInput string

	for {

		fmt.Println("\n-------------------------------------------")

		fmt.Print("Ваш ход (камень, ножницы, бумага): ")

		_, err := fmt.Scanln(&playerInput)

		if err != nil {
			fmt.Println("Ошибка ввода.Попробуйте еще раз!")
			continue
		}

		if playerInput == "выход" || playerInput == "q" {

			fmt.Println("Спасибо за игру! До свидания.")

			break
		}

		if playerInput != "камень" && playerInput != "ножницы" && playerInput != "бумага" {
			fmt.Println("Некорректный ввод. Попробуйте снова!")
			continue
		}

		computerMove := GetComputerMove()

		fmt.Printf("Вы выбрали: %s\n", playerInput)

		fmt.Printf("Компьютер выбрал: %s\n", computerMove)

		result := DetermineWinner(playerInput, computerMove)

		fmt.Println("Результат:", result)

	}

}
