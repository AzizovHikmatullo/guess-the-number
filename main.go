package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
)

const filename = "results.json"

var difficulties = map[string]Difficulty{
	"1": {"Easy", 50, 15},
	"2": {"Medium", 100, 10},
	"3": {"Hard", 200, 5},
}

type Difficulty struct {
	Name      string
	MaxNumber int
	MaxTries  int
}

type Result struct {
	Date    string `json:"date"`
	Outcome string `json:"outcome"`
	Tries   int    `json:"tries"`
}

func readInput(reader *bufio.Reader) (string, error) {
	input, err := reader.ReadString('\n')

	if err != nil && len(input) == 0 {
		return "", err
	}

	return strings.TrimSpace(input), nil
}

func getNumberInput(reader *bufio.Reader, min, max int) (int, error) {
	for {
		input, err := readInput(reader)
		if err != nil {
			return 0, err
		}

		number, err := strconv.Atoi(input)

		if err != nil {
			color.Red("Please enter a valid number!\n")
			continue
		}

		if number < min || number > max {
			color.Red(
				"Please enter a number between %d and %d!\n",
				min, max,
			)
			continue
		}

		return number, nil
	}
}

func selectDifficulty(reader *bufio.Reader) (Difficulty, error) {
	fmt.Println("\nChoose your difficulty:")
	fmt.Println("(1) Easy: 1–50, 15 tries")
	fmt.Println("(2) Medium: 1–100, 10 tries")
	fmt.Println("(3) Hard: 1–200, 5 tries")

	for {
		fmt.Print("Your choice: ")

		input, err := readInput(reader)
		if err != nil {
			return Difficulty{}, err
		}

		difficulty, ok := difficulties[input]
		if !ok {
			color.Red("Invalid difficulty. Choose 1, 2 or 3.\n")
			continue
		}

		return difficulty, nil
	}
}

func generateNumber(max int) int {
	return rand.Intn(max) + 1
}

func compareNumbers(guess, secret int) int {
	switch {
	case guess < secret:
		return -1
	case guess > secret:
		return 1
	default:
		return 0
	}
}

func getHint(guess, secret int) string {
	difference := guess - secret

	if difference < 0 {
		difference = -difference
	}

	switch {
	case difference <= 5:
		return "🔥 Hot"
	case difference <= 15:
		return "🙂 Warm"
	default:
		return "❄️ Cold"
	}
}

func saveResult(result Result) error {
	var results []Result

	data, err := os.ReadFile(filename)

	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &results); err != nil {
			return err
		}
	}

	results = append(results, result)

	data, err = json.MarshalIndent(results, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func game(reader *bufio.Reader) {
	difficulty, err := selectDifficulty(reader)
	if err != nil {
		color.Red("Input error:\n", err)
		return
	}

	secret := generateNumber(difficulty.MaxNumber)
	pastTries := make([]int, 0, difficulty.MaxTries)

	fmt.Printf(
		"\nThe 'Guess the Number' game - from 1 to %d has started!\n",
		difficulty.MaxNumber,
	)
	fmt.Printf("Difficulty: %s\n", difficulty.Name)
	fmt.Printf("Guess the number in %d tries!\n\n", difficulty.MaxTries)

	outcome := "loss"
	won := false

	for len(pastTries) < difficulty.MaxTries {
		color.White(
			"Try #%d - Enter a number: ",
			len(pastTries)+1,
		)

		guess, err := getNumberInput(reader, 1, difficulty.MaxNumber)
		if err != nil {
			color.Red("Input error:\n", err)
			return
		}

		pastTries = append(pastTries, guess)

		switch compareNumbers(guess, secret) {
		case -1:
			fmt.Println("The secret number is higher👆")
		case 1:
			fmt.Println("The secret number is lower👇")
		case 0:
			color.Green("You guessed it!🙌\n")
			color.Green("Game over! You won!\n")
			won = true
		}

		if won {
			break
		}

		fmt.Println(getHint(guess, secret))
		fmt.Println("Your tries:", pastTries)
		fmt.Println()
	}

	if won {
		outcome = "win"
	} else {
		color.Red("You lost!😢\n")
		fmt.Printf("The secret number was: %d\n", secret)
	}

	result := Result{
		Date:    time.Now().Format(time.RFC3339),
		Outcome: outcome,
		Tries:   len(pastTries),
	}

	if err := saveResult(result); err != nil {
		color.Red("Error saving result:\n", err)
	} else {
		color.Green("Result saved successfully!\n")
	}

	fmt.Println("Your tries:", pastTries)
}

func playAgain(reader *bufio.Reader) bool {
	for {
		fmt.Print("\nDo you want to play again? (yes/no): ")

		input, err := readInput(reader)
		if err != nil {
			return false
		}

		switch strings.ToLower(input) {
		case "yes", "y", "1":
			return true
		case "no", "n", "0":
			return false
		default:
			fmt.Println("Please enter yes (y, 1) or no (n, 0).")
		}
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("GUESS THE NUMBER")

	for {
		game(reader)

		if !playAgain(reader) {
			break
		}
	}

	fmt.Println("\nGoodbye!")
}
