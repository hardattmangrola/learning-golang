package main

import (
	"fmt"
)

// func swap(x int, y int) (int, int) {
// 	return y, x
// }

type Vertex struct {
	X int
	Y int
}

var (
	v1 = Vertex{1, 2}
	v2 = Vertex{X: 2}
	p  = Vertex{}
	q  = Vertex{Y: 3}
)

func PrintSlice(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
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

	s := []int{1, 2, 3}
	s = append(s, 4)
	fmt.Println(s)
	s = append(s, 5, 6)
	fmt.Println(s)
}
