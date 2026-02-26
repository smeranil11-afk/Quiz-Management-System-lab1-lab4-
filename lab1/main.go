package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

//////////////////////////////////////////////////////////////
// 1️⃣ STRUCT DEFINITIONS
//////////////////////////////////////////////////////////////

// Question structure
type Question struct {
	Text          string   `json:"text"`
	Options       []string `json:"options"`
	CorrectAnswer int      `json:"correct_answer"`
}

// UserSession structure
type UserSession struct {
	Name         string `json:"name"`
	PasswordHash string `json:"password_hash"`
	Score        int    `json:"score"`
}

//////////////////////////////////////////////////////////////
// 2️⃣ ERROR HANDLING HELPER
//////////////////////////////////////////////////////////////

func checkError(err error) {
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

//////////////////////////////////////////////////////////////
// 3️⃣ SAVE SESSION (MARSHALING)
//////////////////////////////////////////////////////////////

func saveSession(session *UserSession) error {
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile("session.json", data, 0644)
	return err
}

//////////////////////////////////////////////////////////////
// 4️⃣ LOAD QUIZ DATA (UNMARSHALING)
//////////////////////////////////////////////////////////////

func loadQuizData() (map[string][]Question, error) {

	file, err := os.ReadFile("quiz.json")
	if err != nil {
		return nil, err
	}

	var quizData map[string][]Question
	err = json.Unmarshal(file, &quizData)
	if err != nil {
		return nil, err
	}

	return quizData, nil
}

//////////////////////////////////////////////////////////////
// 5️⃣ PASSWORD HASHING (BCRYPT)
//////////////////////////////////////////////////////////////

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

//////////////////////////////////////////////////////////////
// MAIN FUNCTION
//////////////////////////////////////////////////////////////

func main() {

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("===== Ultimate Movie Quiz =====")

	// Using POINTER for session
	session := &UserSession{}

	//////////////////////////////////////////////////////////////
	// USER REGISTRATION
	//////////////////////////////////////////////////////////////

	fmt.Print("Enter your name: ")
	name, err := reader.ReadString('\n')
	checkError(err)

	session.Name = strings.TrimSpace(name)
	session.Score = 0

	fmt.Print("Enter password: ")
	pass, err := reader.ReadString('\n')
	checkError(err)

	pass = strings.TrimSpace(pass)

	// Hash password using bcrypt
	hashedPass, err := hashPassword(pass)
	checkError(err)

	session.PasswordHash = hashedPass

	fmt.Println("User registered successfully!\n")

	//////////////////////////////////////////////////////////////
	// LOAD QUIZ DATA (UNMARSHAL)
	//////////////////////////////////////////////////////////////

	quizData, err := loadQuizData()
	checkError(err)

	//////////////////////////////////////////////////////////////
	// GENRES ARRAY
	//////////////////////////////////////////////////////////////

	var genres = []string{"Sci-Fi", "Action", "Comedy"}

	//////////////////////////////////////////////////////////////
	// MAIN GAME LOOP
	//////////////////////////////////////////////////////////////

	for {

		fmt.Printf("\nHello %s! Select Genre (or type exit):\n", session.Name)

		for i, g := range genres {
			fmt.Printf("%d. %s\n", i+1, g)
		}

		fmt.Print("Choice: ")
		input, err := reader.ReadString('\n')
		checkError(err)

		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "exit" {
			break
		}

		choice, err := strconv.Atoi(input)
		if err != nil || choice < 1 || choice > len(genres) {
			fmt.Println("Invalid input. Please enter valid number.")
			continue
		}

		selectedGenre := genres[choice-1]
		questions := quizData[selectedGenre]

		fmt.Printf("\nStarting %s Quiz...\n", selectedGenre)

		for i, q := range questions {

			fmt.Printf("\nQ%d: %s\n", i+1, q.Text)

			for _, opt := range q.Options {
				fmt.Println(opt)
			}

			fmt.Print("Your Answer: ")
			ansStr, err := reader.ReadString('\n')
			checkError(err)

			ansStr = strings.TrimSpace(ansStr)

			ansInt, err := strconv.Atoi(ansStr)
			if err != nil {
				fmt.Println("Please enter a valid number.")
				continue
			}

			if ansInt == q.CorrectAnswer {
				fmt.Println("Correct!")
				session.Score += 10
			} else {
				fmt.Println("Wrong!")
			}
		}
	}

	//////////////////////////////////////////////////////////////
	// SAVE SESSION (MARSHAL TO JSON)
	//////////////////////////////////////////////////////////////

	err = saveSession(session)
	checkError(err)

	fmt.Printf("\nGame Over! Final Score for %s: %d\n", session.Name, session.Score)
	fmt.Println("Session saved to session.json")
}
