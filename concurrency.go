package main

import (
	"fmt"
	// "time"
)


//we use goroutines to achieve concurrency -> this is go's way of concurrency

// func say(s string){
// 	for i:=0; i<5; i++{
// 		time.Sleep(100 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }

// func main(){
// 	go say("world") // this will run the say function in a new goroutine
// 	say("hello") // this will run the say function in the main goroutine
// }

//the other new go routines spawns from the main goroutine and run concurrently with the main goroutine
// the moment the main goroutine is executed, the new go routines are also executed

//concurrency means the order is not specified, it is not sequential, it is concurrent, it depends on the OS scheduler and ur language runtime


//channels -> channels are the data types which helps to communicate between goroutines

func sum(s []int, c chan int){
	sum := 0
	for _, v := range s {
		sum += v
	}
	c <- sum // this will send the value of sum to the channel c
}

func main(){
	s := []int{7, 2, 8, -9, 4, 0}
	c := make(chan int) //c is a channel of type int
	go sum(s[:len(s)/2], c) // this is spawning a new goroutine to run the sum function
	go sum(s[len(s)/2:], c) // this is spawning a new goroutine to run the sum function and sending the value of sum to the channel c
	x, y := <-c, <-c // this will receive the value of sum from the channel c
	fmt.Println(x, y, x+y) // this will print the value of x, y and x+y
}

//most importat is that recieving from a channel is a blocking operation, it will wait for the value to be sent to the channel


// there are two types of channels -> buffered and unbuffered

//buffered channels -> it acts as a queue , until the buffer is full, the channel is not blocked
//unbuffered channels -> it acts as a stack , until the value is sent to the channel, the channel is blocked