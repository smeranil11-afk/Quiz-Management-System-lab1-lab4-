package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// 4) Structs: Define the structure of a Quiz Question
type Question struct {
	Text          string
	Options       []string // 3) Slices: Options are a slice because length can vary
	CorrectAnswer int
}

// 4) Structs: specific to the user's session
type UserSession struct {
	Name  string
	Score int
}

func main() {
	// 1) Variables: Declare specific variables
	var session UserSession
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Welcome to the Ultimate Movie Quiz!")
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	session.Name = strings.TrimSpace(name)
	session.Score = 0

	// 3) Arrays: Fixed number of genres
	var genres [3]string = [3]string{"Sci-Fi", "Action", "Comedy"}

	// 4) Maps: Map genre string to a slice of Questions
	quizData := make(map[string][]Question)

	// Initialize data (Slices within the map)
	quizData["Sci-Fi"] = []Question{
		{
			Text:          "Who directed 'Inception'?",
			Options:       []string{"1. Spielberg", "2. Nolan", "3. Cameron", "4. Lucas"},
			CorrectAnswer: 2,
		},
		{
			Text:          "What is the name of the AI in '2001: A Space Odyssey'?",
			Options:       []string{"1. TARS", "2. HAL 9000", "3. Skynet", "4. Cortana"},
			CorrectAnswer: 2,
		},
	}
	quizData["Action"] = []Question{
		{
			Text:          "Who played John Wick?",
			Options:       []string{"1. Keanu Reeves", "2. Tom Cruise", "3. Brad Pitt", "4. Pierce Brosnan"},
			CorrectAnswer: 1,
		},
		{
			Text:          "In 'Die Hard', where does the action take place?",
			Options:       []string{"1. Nakatomi Plaza", "2. Empire State Building", "3. Burj Khalifa", "4. The Pentagon"},
			CorrectAnswer: 1,
		},
	}
	quizData["Comedy"] = []Question{
		{
			Text:          "Who is the lead actor in 'Ace Ventura'?",
			Options:       []string{"1. Adam Sandler", "2. Jim Carrey", "3. Ben Stiller", "4. Steve Carell"},
			CorrectAnswer: 2,
		},
	}

	for {
		// 2) Control Flow: Loop for the main menu
		fmt.Printf("\nHello %s, please select a genre (or type 'exit' to quit):\n", session.Name)
		
		// 2) Control Flow: Range loop over Array
		for i, g := range genres {
			fmt.Printf("%d. %s\n", i+1, g)
		}

		fmt.Print("Choice: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "exit" {
			break
		}

		var selectedGenre string
		// 2) Control Flow: Switch statement
		switch input {
		case "1", "Sci-Fi":
			selectedGenre = "Sci-Fi"
		case "2", "Action":
			selectedGenre = "Action"
		case "3", "Comedy":
			selectedGenre = "Comedy"
		default:
			fmt.Println("Invalid selection, please try again.")
			continue
		}

		fmt.Printf("\nStarting %s Quiz...\n", selectedGenre)
		questions := quizData[selectedGenre]
		
		// 2) Control Flow: Iterate over Slice of questions
		for i, q := range questions {
			fmt.Printf("\nQ%d: %s\n", i+1, q.Text)
			for _, opt := range q.Options {
				fmt.Println(opt)
			}

			fmt.Print("Your Answer (1-4): ")
			ansStr, _ := reader.ReadString('\n')
			ansStr = strings.TrimSpace(ansStr)
			
			// Simple conversion for demo purposes (assuming valid int input for now, or handling string match)
			// Using switch for answer checking
			var ansInt int
			fmt.Sscanf(ansStr, "%d", &ansInt)

			if ansInt == q.CorrectAnswer {
				fmt.Println("Correct!")
				session.Score += 10
			} else {
				fmt.Println("Wrong answer.")
			}
		}
	}

	fmt.Printf("\nGame Over! Final Score for %s: %d\n", session.Name, session.Score)
}
