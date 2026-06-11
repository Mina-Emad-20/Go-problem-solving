package main

import (
	"fmt"
)

// creating the size because sudoku game is 9x9
const size = 9

// 1- function name is capital to call it in main function
// 2- input rows from the user each row is a string of nine characters
// 3- ouput board as a 2D slice of integers
// 4- output error if somthing goes wrong
func BuildingBoard(args []string) ([][]int, error) {
	// 1- chack if the user gave exactly nine rows
	// 2- if not return nil and an error message
	if len(args) != size {
		return nil, fmt.Errorf("invalid number of row")
	}
	// 1- using make with array to allocate a 9 rows in memory
	// 2- crate an array with nine rows as the size
	// 3- each row hold nine intergers
	board := make([][]int, size)
	// 1- looping through each row index
	// 2- chech if the string input has nine characters
	// 3- if not return error with the row number
	for i := 0; i < size; i++ {
		if len(args[i]) != size {
			return nil, fmt.Errorf("row %d has an invalid length", i+1)
		}

		// create a new row with nine integers
		row := make([]int, size)
		// 1- looping through each character
		for j := 0; j < size; j++ {
			char := args[i][j]
			// 1- if the character is Dot store zero
			// 2- zero means an empty place
			// else =>
			// 1- if the character is not a Dot it must be a number
			// 2-  if the number is out of one to nine return error with num of row and column
			if char == '.' {
				row[j] = 0
			} else if char >= '1' && char <= '9' {
				row[j] = int(char - '0')
			} else {
				return nil, fmt.Errorf("row %d contains invalid character at column %d", i+1, j+1)
			}
		}
		// after fitching all columns save the row into broad
		board[i] = row

	}
	// if everything is valid return board
	return board, nil
}
