package main

import (
	"fmt"
	"math"
	"time"
)

// func swap(x int, y int) (int, int) {
// 	return y, x
// }

// type Vertex struct {
// 	X int
// 	Y int
// }

// var (
// 	v1 = Vertex{1, 2}
// 	v2 = Vertex{X: 2}
// 	p  = Vertex{}
// 	q  = Vertex{Y: 3}
// )

// func PrintSlice(s string, x []int) {
// 	fmt.Printf("%s len=%d cap=%d %v\n",
// 		s, len(x), cap(x), x)
// }

// var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

// var m map[string]Vertex

// func compute(fn func(float64, float64) float64) float64 {
// 	return fn(3, 4)
// }

// func adder() func(int) int {
// 	sum := 0
// 	return func(x int) int {
// 		sum += x
// 		return sum
// 	}
// }

// // defining method
// // value receiver
// func (v Vertex) Abs() int {
// 	return v.X*v.X + v.Y*v.Y
// }

// // pointer receiver
// func (v *Vertex) Scale(f int) {
// 	v.X = v.X * f
// 	v.Y = v.Y * f
// }

// myfloat type and its method
type MyFloat float64

func (f MyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

// struct and method assigned to it
type Vertex struct {
	X, Y float64
}

func (v *Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.X)
}

// interface
type Abser interface {
	Abs() float64
}

func do(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Printf("twice %v is %v\n", v, 2*v)
	case string:
		fmt.Printf("%q is %v byte long\n", v, len(v))
	default:
		fmt.Printf("I don't know the type %T\n", v)
	}
}

type Person struct {
	Name string
	Age  int
}

// implement stringer
func (p Person) String() string {
	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
}

type MyError struct {
	When time.Time
	What string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("at %v, %s", e.When, e.What)
}

func run() error {
	return &MyError{
		time.Now(),
		"it didn't work",
	}
}

// Index return the index of x in s or -1 if not found.
// Generic Function
func Index[T comparable](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}
func say(s string) {
	for i := 0; i < 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Println(s)
	}
}
func sum(s []int, c chan int) {
	sum := 0
	for _, v := range s {
		sum += v
	}
	c <- sum // send sum to c
}

//	func fibonacci(n int, c chan int) {
//		x, y := 0, 1
//		for i := 0; i < n; i++ {
//			c <- x
//			x, y = y, x+y
//		}
//		close(c)
//	}
func fibonacci(c, quit chan int) {
	x, y := 0, 1
	for {
		select {
		case c <- x:
			x, y = y, x+y
		case <-quit:
			fmt.Println("quit")
			return
		}
	}
}
func main() {
	// a, b := 2, 1
	// fmt.Println(a, b)

	// Explicit Type Conversion Required
	// var x, y int = 3, 4
	// var f float64 = math.Sqrt(float64(x*x + y*y))
	// var z uint = uint(f)
	//fmt.Println(x, y, z)

	// s := "Hello" Type inference by compiler at runtime
	// fmt.Printf("Type: %T and Value: %q", s, s)

	// sum := 0
	// for i := 0; i < 10; i++ {
	// 	sum += i
	// }
	// fmt.Println("Sum:", sum)

	// Infinite loop pattern used in go routines where it can constantly look for signals
	// sum := 1
	// for {
	// 	if sum > 100 {
	// 		break
	// 	}
	// 	sum += sum
	// }
	// fmt.Println(sum)

	// defer fmt.Println("World")
	// fmt.Println("Hello")

	// os := "Darwin"
	// switch {
	// case os == "Darwin":
	// 	fmt.Println("darwin os")
	// default:
	// 	fmt.Println("Other Os")
	// }
	// No Explicit break required

	// pointers:
	// i := 20
	// p := &i
	// fmt.Println(p)
	// *p = 10
	// fmt.Println(i)

	// struct:
	// v := Vertex{1, 3}
	// v.Y = 2
	// fmt.Println(v)

	//fmt.Println(v1, v2, p, q)

	// arrays:
	// var a [2]string
	// a[0] = "hello"
	// a[1] = "world"
	// fmt.Println(a)
	// fmt.Println(a[0], a[1])

	//slices: [start:end] end is exclusive
	// primes := [6]int{2, 3, 5, 7, 9, 11}
	// var s []int = primes[1:4]

	// s := []struct {
	// 	i int
	// 	j int
	// }{
	// 	{2, 3},
	// 	{3, 4},
	// }

	// var s []int
	// fmt.Println("len: cap: value:", len(s), cap(s), s)
	// if s == nil {
	// 	fmt.Println("nil !!")
	// }
	// a := make([]int, 5)
	// fmt.Println(a)
	// b := make([]int, 3, 5)
	// PrintSlice(b)

	//2D Array
	// board := [][]string{
	// 	[]string{"_", "_", "_"},
	// 	[]string{"_", "_", "_"},
	// 	[]string{"_", "_", "_"},
	// }
	// board[0][1] = "X"
	// board[1][1] = "O"
	// board[2][0] = "X"
	// for i := 0; i < len(board); i++ {
	// 	fmt.Printf("%s\n", strings.Join(board[i], " "))
	// }

	// adding element to slice
	// s := []int{1, 2, 3}
	// s = append(s, 4)
	// fmt.Println(s)
	// s = append(s, 5, 6)
	// fmt.Println(s)

	// v is copy of value (not the value itself)
	// for i, v := range pow {
	// 	fmt.Printf("2**%d= %d\n", i, v)
	// }

	// m = make(map[string]Vertex)
	// m["Bells Labs"] = Vertex{1, 3}
	// var m = map[string]Vertex{
	// 	"Pair1": Vertex{1, 2},
	// 	"Pair2": Vertex{2, 2},
	// }
	// fmt.Println(m["Bells Labs"])
	// fmt.Println(m["Pair2"])

	// m := make(map[string]int)
	// m["Answer"] = 42
	// fmt.Println("value: ", m["Answer"])
	// m["Answer"] = 48
	// fmt.Println("value: ", m["Answer"])
	// delete(m, "Answer")
	// fmt.Println("value: ", m["Answer"])
	// m["one"] = 1
	// m["two"] = 2
	// for key, value := range m {
	// 	fmt.Println(key, ":", value)
	// }

	// composition
	// hypot := func(x, y float64) float64 {
	// 	return math.Sqrt(x*x + y*y)
	// }
	// fmt.Println(hypot(5, 12))
	// fmt.Println(compute(hypot))
	// fmt.Println(compute(math.Pow))

	//closure
	// pos, neg := adder(), adder()
	// for i := 0; i < 10; i++ {
	// 	fmt.Println(
	// 		pos(i),
	// 		neg(-2*i),
	// 	)
	// }

	//method
	//v := Vertex{3, 4}
	//fmt.Println(v.Abs())

	// var a Abser
	// f := MyFloat(-math.Sqrt2)
	// v := Vertex{3, 4}

	// a = f  // a MyFloat implements Abser
	// a = &v // a *Vertext implements Abser

	//a = v
	//v is Vertex not *vertex and does not implement Abser

	//fmt.Println(a.Abs())
	// var i interface{} = "hello"
	// // type assertion
	// s, ok := i.(string)
	// fmt.Println(s, ok)
	// f, ok := i.(float64)
	// fmt.Println(f, ok)

	// f = i.(float64) //panic
	// fmt.Println(f)

	// do(21)
	// do("hello")
	// do(true)

	// a := Person{"Arthur Dent", 42}
	// z := Person{"Zaphod Beeblebrox", 9001}
	// fmt.Println(a, z)

	// if err := run(); err != nil {
	// 	fmt.Println(err)
	// }

	//Using Index for a slice of ints
	// si := []int{10, 20, 15, -10}
	// fmt.Println(Index(si, 15))

	// //Using Index for a slice of string
	// ss := []string{"foo", "bar", "baz"}
	// fmt.Println(Index(ss, "hello"))

	//Concurrency
	// go say("world") // spawns a new goroutine
	// say("hello")    // main goroutine

	// s := []int{7, 2, 8, -9, 4, 0}

	// c := make(chan int)
	// go sum(s[:len(s)/2], c)
	// go sum(s[len(s)/2:], c)
	// x, y := <-c, <-c // receive from c
	// // note: receiving from a channel is a blocking execution.
	// fmt.Println(x, y, x+y)

	// c := make(chan int, 10)
	// go fibonacci(cap(c), c)
	// for i := range c {
	// 	fmt.Println(i)
	// }

	c := make(chan int) // unbuffered channel
	quit := make(chan int)
	// anonymous function
	go func() {
		for i := 0; i < 10; i++ {
			fmt.Println(<-c)
		}
		quit <- 0
	}()
	fibonacci(c, quit)
}
