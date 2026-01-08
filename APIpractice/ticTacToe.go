package APIpractice

import "fmt"

const Size = 3

// prints a [3][3] board
func boardIs(board [][]string) {
	for i := 0; i < Size; i++ {
		for j := 0; j < Size; j++ {
			fmt.Print(board[i][j], " ")
		}
		fmt.Println()
	}
}

// check win probabilities
func checkwin(board [][]string, Player string) bool {
	//win chances for Rows and Columns
	for i := 0; i < Size; i++ {
		if board[i][0] == Player && board[i][1] == Player && board[i][2] == Player {
			return true
		}
		if board[0][i] == Player && board[1][i] == Player && board[2][i] == Player {
			return true
		}
	}
	//Win chances for Diagonals
	if board[0][0] == Player && board[1][1] == Player && board[2][2] == Player {
		return true
	}
	if board[0][2] == Player && board[1][1] == Player && board[2][0] == Player {
		return true
	}
	return false

}

// Draw condition
func isDraw(board [][]string) bool {
	for i := 0; i < Size; i++ {
		for j := 0; j < Size; j++ {
			if board[i][j] != "X" && board[i][j] != "O" {
				return false
			}
		}
	}
	return true
}

// kinda main func that wraps the program
func TicTacToe() {
	board := [][]string{
		{"1", "2", "3"},
		{"4", "5", "6"},
		{"7", "8", "9"},
	}
	Player := "X"

	for {
		boardIs(board)
		//Takes player choice
		fmt.Printf("Player<%s> enter choice<1-9>:", Player)

		var move int
		fmt.Scan(&move)
		//check if valid choice
		if move < 1 || move > 9 {
			fmt.Println("Invalid move.")
			continue
		}

		//convert 1D number to 2D matrix
		//takes move and finds the cordinate[i][j]
		row := (move - 1) / Size
		col := (move - 1) % Size
		//condition to avoid overlapping
		if board[row][col] == "X" || board[row][col] == "O" {
			fmt.Println("Already taken.")
			continue
		}

		board[row][col] = Player

		//check win condition
		if checkwin(board, Player) {
			boardIs(board)
			fmt.Printf("Player %s Wins", Player)
			break
		}
		//check Draw condition
		if isDraw(board) {
			boardIs(board)
			fmt.Println("It's a draw.")
			break
		}
		//switch player
		if Player == "X" {
			Player = "O"
		} else {
			Player = "X"
		}
	}
}
