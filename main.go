/**
 * Author: Miles Aube
 * Version: 1.0.0
 * Date: 2025-12-10
 * Fileoverview: This program stores and displays a list of best friends in
 * forward and reverse order.
 */

package main

import ("fmt")

func main() {

	// constants and variables
	var friends [10]string

	// input
	for index := 0; index < 10; index++ {
		fmt.Printf("Enter friend #%d (oldest → newest): ", index+1)
		fmt.Scan(&friends[index])
	}

	// output (forward)
	fmt.Println("\nHere is your list of best friends in order of length of friendship starting from oldest friend to newest friend:")

	var forwardOutput string = ""

	for index := 0; index < 10; index++ {
		forwardOutput = forwardOutput + friends[index]

		if index < 9 {
			forwardOutput = forwardOutput + ", "
		} else {
			forwardOutput = forwardOutput + "."
		}
	}

	fmt.Println(forwardOutput)

	// output (reverse)
	fmt.Println("Here is your list of best friends in reverse order of length of friendship starting from newest friend to oldest friend:")

	var reverseOutput string = ""

	for index := 9; index >= 0; index-- {
		reverseOutput = reverseOutput + friends[index]

		if index > 0 {
			reverseOutput = reverseOutput + ", "
		} else {
			reverseOutput = reverseOutput + "."
		}
	}

	fmt.Println(reverseOutput)

	fmt.Println("\nDone.")
}