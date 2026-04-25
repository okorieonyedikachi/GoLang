package main

import "fmt" // for formatting and printing output

// there must be one main fuction in the project because it is the entry point of the program
func main() {
	// VARIABLES
	var nameOne = "Mario"
	var nameTwo string // this is declaring a variable for future use

	// this is redeclaring the variable nameOne and nameTwo with new values
	nameOne = "Luigi"
	nameTwo = "Peach"

	nameThree := "Dannie" // this is a short declaration for declaring and initializing a variable in one line, THIS CANNOT BE USED OUTSIDE A FUNCTION

	//INT
	var ageOne int = 30
	ageTwo := 25

	// bits and memory

	var ageThree int8 = 127 // this is the maximum value for int8, if we try to assign a value greater than 127, it will cause an overflow and wrap around to the negative side, check documentatio for ranges

	// PRINTING AND FORMATTING STRINGS
	fmt.Print("hello") //this doesn't ad a new line like the Println, to add a new line it is done manually, by adding \n
	fmt.Print("world! \n")
	fmt.Println("my age is", ageOne, "and my name is", nameOne)

	//formatted strings is a way to create a variable with string embedded inside (%_ is a format specifier)
	fmt.Printf("my age is %v and my name is %q \n", ageTwo, nameTwo)
	//%v is a format specifier for variables, %q puts "" on the string when outputted(%q will not work for intergers)

	fmt.Printf("age is of type %T \n", ageOne) //%T get the type

	fmt.Printf("you scored %0.1f points \n", 250.48) // %f will print a lot of decimal places (float), to roundoff to 2dp %0.2f

	//Sprintf (save formatted strings)
	var formattedString = fmt.Sprintf("my name is %v, and my age is %v", nameThree, ageThree)
	fmt.Println("this is the saved string:", formattedString)

	//ARRAYS - Arrays has fixed lengths, once declared it has to have the specific length, the declared type has be as it is.

	// var ages [3]int = [3]int{20,30,40,}
	var ages = [3]int{35, 60, 40} // shorthand

	fmt.Println(ages, len(ages)) //len() method, states the array length

	names := [4]string{"danny", "mario", "yoshi", "Mia"}
	names[1] = "luigi" // to change the value of an array position, in this case, postition 1

	//SLICES - are like arrays from other languages where you can change the length by adding or taking away from it. you can manipulate slices. slices use array under the hood

	var scores = []int{100, 40, 80}
	scores[2] = 200
	scores = append(scores, 87) // append method under the hood returns a new slice, and then the variable is overwritten with the new slice

	// slice ranges : a way to get a range of elements from an existing slice and store them in a new slice

	rangeOne := names[1:3]  //range is inclusive of the first number but not of the second
	rangeTwo := names[2:]   // this range says display from second position to the end of the slice
	rangeThree := names[:3] //range from the start to position 3 but not including position 3
	fmt.Println(rangeOne, rangeTwo, rangeThree)

	rangeOne = append(rangeOne, "koopa") // ranges can be appended
}
