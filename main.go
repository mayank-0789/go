package main

import (
	"fmt"
	"math"
)

func swap(x,y string) (string, string) {
	return y, x //go has capabilities to return multiple values
}

func add(x,y int) int {
	return x + y
}

func split(sum int) (x,y int){ // we have already defined the type of the return values in the function signature and the value of x and y initalised to 0
	x = sum*4/9
	y = sum - x
	return
}

func split2(sum int) (int, int) {
	x := sum*4/9 // this := automically Declares new variables and assigns values in one step but '=' is used to assign values to already declared variables
	y := sum - x
	return x, y
}

// func main() {
// 	fmt.Println("Hello, World!")

// 	fmt.Println(swap("hello", "world")) // output: world hello can be done in this way

// 	a, b := swap("hello", "world")
// 	fmt.Println(a, b) // output: world hello can be done in this way

// 	z := add(1, 2)
// 	fmt.Println(z) // output: 3

// 	x, y := split(17)
// 	fmt.Println(x, y) 

// 	x2, y2 := split2(17)
// 	fmt.Println(x2, y2) 
// }


//varibale

//:= this type of varibale declaration is only used inside the function body
//other types of variable declaration
// var <name> <type> for this type variable declaration their initial value is 0 for int and false for bool and "" for string
// var <name> = <value> //this will automatically infer the type of the variable

//multiple variable declaration
// var (
// name   string = "John"
// age    int = 20
// isStudent bool = true
// )


//loops
//go only has for loop

//scoping and shadowing -> go thru urself 

//defer - when there is defer keyword, the function call is deferred to the end of the function, the particular deffered statement gets into a stack and is executed in LIFO order
// why do we have defer? -> when we have to open a file and we want to close it after the function is executed, we can use defer to close the file after the function is executed
// if we use manuale closing in the end of function and some error occurs in the middle, the file will not be closed, so we use defer to close the file after the function is executed, even if error is occured go is configured in a way it will pick it up from stack and close the file
// func main(){
// 	sum := 0
// 	for i:=0; i<10; i++{
// 		sum += i
// 	}
// 	fmt.Println(sum)
// }




//refrence types -> pointer, slice, function, map, channel

//pointers
// func main(){
// 	i, j := 42, 2701

// 	p := &i // & operator generates a pointer to its operand.
// 	fmt.Println(*p) // read i through the pointer p
// 	*p = 21 // set i through the pointer p
// 	fmt.Println(i) // see the new value of i

// 	p = &j // change the pointer p to point to j
// 	*p = *p / 37 // divide j through the pointer p
// 	fmt.Println(j) // see the new value of j
// }

//*<variable> -> gives the value of the variable that the pointer is pointing to


//structs -> one of the two aggregate types -> array and struct
// Aggregate data types are composite types that group multiple values into a single value. In Go, there are two aggregate types:
type Vertex struct {
	X int
	Y int
}

// func main(){
// 	v := Vertex{1, 2}
// 	fmt.Println(v)

// 	//we can access the fields of a struct using the dot operator
// 	v.X = 5
// 	fmt.Println(v)

// 	fmt.Println(v.X)

// 	//pointer with struct
// 	p := &v
// 	(*p).X = 1e9 //this is equivalent to (*p).X = 1e9
// 	fmt.Println(v)
// }

//arryas -> collection of elements of the same type

var a = [5]int{1, 2, 3, 4, 5} //this is an array of 5 integers
//a := [5]int{1, 2, 3, 4, 5}
// fmt.Println(a) //this wont run directly , we need to run it in a function
// func main(){
// 	fmt.Println(a)
// }

// important note -> we dont use arrays  frequently in go, we use slices instead, arrays are fixed in size and slices are dynamic in size
//slice are also referenced types, they are not like arrays, they are like pointers to the array
// func main(){
// 	fmt.Println(a)

// 	s := a[1:4] //this is a slice of the array a from index 1 to 3 (end index is excluded)
// 	fmt.Println(s)
// }


// func main (){
	
// 	names := [4]string{
// 		"John",
// 		"Paul",
// 		"George",
// 		"Ringo",
// 	}

// 	fmt.Println(names)

// 	a := names[0:2]
// 	b := names[1:3]
// 	fmt.Println(a, b)

// 	b[0] = "XXX"  //kyuki slices works as pointer to the array, so if we change the value of b[0], it will change the value of a[0] also
// 	fmt.Println(a, b)
// 	fmt.Println(names)
// }

type Vertex2 struct {
	i int
	b bool
}
// func main(){
// 	q := []int {2, 3, 5, 7, 11, 13}
// 	fmt.Println(q)

// 	r := []bool {true, false, true, true, false}
// 	fmt.Println(r)

// 	s := []Vertex2{
// 		{1, true},
// 	}
// 	fmt.Println(s)
// }

//slice has three components -> pointer to the array, length of the slice and capacity of the slice
//pointer to the array -> it is the address of the first element of the slice
//length of the slice -> it is the number of elements in the slice
//capacity of the slice -> it is the number of elements in the array that the slice is referencing (length of the array)
//capacity is counted as where the first element is pointing to and from there to end of the array (refer to image for more info)

// func main(){
// 	s := []int{2, 3, 5, 7, 11, 13}
// 	printSlice(s)

// 	s = s[:0]
// 	printSlice(s)

// 	s = s[:4] //this will extend the length of the slice to 4, but the capacity will remain the same
// 	printSlice(s)

// 	s = s[2:] //drop the first 2 elements
// 	printSlice(s) 
// }

// func printSlice(s []int){
// 	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
// }

//zero value of a slice is nil

//one more way of creating a slice is using make function
//make function is used to create a slice, map, channel, all the reference types
//make function takes three arguments -> type of the slice, length of the slice and capacity of the slice

// func main(){
// 	a := make([]int, 5)
// 	printSlice(a)

// 	b := make([]int, 0, 5)
// 	printSlice(b)

// 	c := b[:2]
// 	printSlice(c)

// 	d := c[2:5]
// 	printSlice(d)
// }

// func printSlice(s []int){
// 	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
// }


//append function -> used to append elements to a slice (it works only on nil slices), takes two arguments -> slice and the element to be appended
// func main(){
// 	var s []int
// 	printSlice(s)

// 	s = append(s, 0)
// 	printSlice(s)

// 	s = append(s, 1)
// 	printSlice(s)
// }

// func printSlice(s []int){
// 	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
// }

//points to remember
//1 while appending single element , when the length and capacity are equal, the capacity is doubled

var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

// func main(){
// 	s := make([]int, 0, 5) //this is an optimal way to create a slice with a length of 0 and a capacity of 5
// 	printSlice(s)

// 	for i := 0; i < 5; i++ {
// 		s = append(s, i)
// 		printSlice(s)
// 	}

// 	// for i:=0; i<len(pow); i++ {
// 	// 	fmt.Printf("2**%d = %d\n", i, pow[i])
// 	// }

// 	for i, v := range pow { //this v brings the copy of the value of the index i in the pow array not the actual value
// 		fmt.Printf("2**%d = %d\n", i, v)
// 	}


// }

// func printSlice(s []int){
// 	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
// }



//MAP -> these are reference types, it has key value pairs
//map keys has to be comparable , the time complexity of the map is O(1)

// type Vertex3 struct {
// 	Lat, Long float64
// }

// var m map[string]Vertex3 //this is a map of string as key and Vertex3 as value

// func main(){
// 	m = make(map[string]Vertex3) //this is a way to create a map
// 	m["Bell Labs"] = Vertex3{
// 		40.68433,
// 		-74.39967,
// 	}
// 	fmt.Println(m["Bell Labs"])
// }
 
//u have only two ways to create a map -> make function and map literal , it will panic if u try to declare it with var 

// func main(){
// 	m := make(map[string]int)

// 	m["Answer"] = 42
// 	fmt.Println("The value:", m["Answer"])

// 	m["Answer"] = 48
// 	fmt.Println("The value:", m["Answer"])

// 	// delete(m, "Answer")
// 	// fmt.Println("The value:", m["Answer"])

// 	// v, ok := m["Answer"] //this is a way to check if the key is present in the map
// 	// fmt.Println("The value:", v, "Present?", ok)

// 	for k, v := range m {
// 		fmt.Println("Key:", k, "Value:", v)
// 	}
// }

//map literals -> this is a way to create a map
//m := map[string]Vertex3{
//	"Bell Labs": Vertex3{
//		40.68433,
//		-74.39967,
//	},
//}


//closures
// func adder() func(int) int {
// 	sum := 0
// 	return func(x int) int {
// 		sum += x
// 		return sum //this innner functions keeps track of the sum of the previous calls even after the outer function is executed
// 	}
// }

// func main(){
// 	pos, neg := adder(), adder()
// 	fmt.Println(pos(1), neg(-2))
// }

//Methods -> go allows u to assign functios to types , whether it is struct, int, string, etc , but the condition is that the type should be defined in the same package as the function

type Vertex4 struct {
	X, Y float64
}

// func (v Vertex4) Abs() float64{  //this (v Vertex4) is called receiver of the function Abs
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }

func Abs(v Vertex4) float64{
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func main(){
	v := Vertex4{3, 4}
	// fmt.Println(v.Abs())
	fmt.Println(Abs(v))
}