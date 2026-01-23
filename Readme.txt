Movie Quiz Walkthrough
I have implemented the Movie Quiz application in Go, demonstrating the following core concepts:

Variables and Structs: defined 
Question
 and 
UserSession
 structs to hold data.
Arrays: Used a fixed-size [3]string for the genre menu.
Slices and Maps: Used map[string][]Question to store dynamic lists of questions per genre.
Control Flow: Utilized for loops, switch statements, and if-else logic for the game mechanics.
Challenge Exploration & Design
Here is an overview of the verification and design decisions made during development.

Challenge Exploration
The primary challenge in this project was creating a non-linear user experience where the user can repeatedly return to a menu and choose different paths (Genres).

State Management: We needed to maintain the user's score across different quiz sessions. This was solved using the 
UserSession
 variable passed through the loop.
Robust Input Handling: The program had to handle raw string input (including newlines) and safely convert it to numbers for menu selection, while also listening for the "exit" command to break the loop.
Data Association: Linking a specific text label (e.g., "Sci-Fi") to a specific set of questions required a data structure that supports efficient lookups.
Design Intent Description
The code structure was chosen to prioritize scalability and readability:

Map for Scalability: By using map[string][]Question, we decoupled the data from the logic. Adding a new genre (e.g., "Horror") only requires adding an entry to the map; the loop and game logic remain untouched.
Structs for Consistency: The 
Question
 struct ensures data integrity. Every question is guaranteed to have valid options and a correct answer index, preventing "structureless" data issues.
Slices for Flexibility: We used []string for Options instead of an array. This allows potential future questions to have 2, 3, or 5 options without changing the code structure (unlike a fixed [4]string array).
Verification Results
Build Verification
Ran go build -o movie_quiz.exe main.go.

Result: Success (Exit Code 0).
Output: Created movie_quiz.exe.
How to Run
Open your terminal in C:\Users\SUBASH\OneDrive\Desktop\projects\lab1.
Run the program:
go run main.go
OR
./movie_quiz.exe