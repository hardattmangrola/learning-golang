## Journey to learning golang begins !! 

Two major ways we code golang projects: 
1) Executables 
2) Library/Package

```go
go mod init github.com/hardattmangrola/basic
go mod download 
// (one cmd to download all dependecies)
```

Functions are used to group logically related statements(block of code).

Println notice P has to be in capital
go is language that support utf-8 encoding
old lang supported ascii encoding

```go
go build main.go 
// generate exectuable
```
go provides a feeature called cross platform single binary exectuable

```go
GOOS=windows GOARCH=amd64 go build .
go run
//(development-> since it cache result)
go build
// (deployment)
```

package data types are only accesible outside package using capital letter.

go is statically typed language
all the types are verified and check during compile time

in go, a function can return multiple values

the colon equals format(:=) is only accessible inside the function not outside.
outside the function the variable declaration has to follow the var pattern.

pattern to follow:
intial value of variable doesn't matter,use
```go
 var i int
``` 
we know intial value and its imp
```go
 i:=0
```
outside function (package level variables)
``` go
var i int
```

when we have hardcoded values , consider having constant with meaningful name.

in go, we only have for loop.

use cases of defer statement:
- closing a file/ database connection- can lead to memory leaks
the defer statement always executes when function returns (even if failed or successful)

datatypes:

basic: int, uint, float32,float64, bool etc.

reference: pointer, slices, function, channel, map

aggregate: array, struct

the json payload from frontend has to be parse into go struct and then you can do downstream processing in your backend.
(serialization/deserialziation -> marshall/unmarshal)

go is statically typed and size=type so arrays cant be resize in go.
so we uses slices instead of array in real life system.
slice internally uses backing array, its properties: length, capacity, pointer
slice does not have the data for itself it points to array.

zero value of reference types are nil.
make is used to intialize reference types.
```go
// arguments of make function
// by default capacity = len if not stated explicity
make(type:, len:, capacity:)
```
slices are dynamic in nature hence preferred
append is a variadic function where we can pass any no of elements in arguments
1) Append one element
2) variadic element
s=[] l=0 c=0
append(s,1) -> new backing arr of l=c=1 created and returned
l=1 c=1
append(s,2) -> new backing arr of l=c=2 created and returned
append(s,3) -> new backing arr of l=3 c=4 created and returned

there is overhead of checking capacity, recalculation and reallocation of memory location so 
if you know the in advance the size use make function.
```go
s:=make([]int,0,5)
```
Maps are used for efficient lookup.
```go
//syntax1
m:=make(map[string]int)
//syntax2:
m:=map[string]int{}

m["key1"]=10
v, ok := m["key2"]
fmt.Println("value: ", v, "Present??", ok)
```
diff between map and struct:
1) we cannot loop over struct like we do in map using range based loop
2) struct has fixed memory location whereas map uses internal alorithm like hashes and bucket to find memory location.
3)  use of stuct: store data, use of map: lookup

functions are first class citizens in go. you can assign function to variable and use it.

methods can be used to define behaviour of the type.

pointer receiver: mutating, if we know large struct 
otherwise go with  value receiver


In go, an interface is a type that defines a set of method signatures, and 
any type that implements those methods implicitly satisfies the interface — no implements keyword is required. 
Interfaces enable polymorphism and flexible design by allowing different concrete types 
to be used interchangeably as long as they provide the required methods.

interfaces has two things:
1) dynamic type 
2) dynamic value

Generics let you write code that works across multiple types while preserving compile‑time safety. 
You define type parameters in square brackets (e.g., [T any]) and restrict them with constraints, which are interfaces describing allowed operations or underlying types

Goroutine is like a lightweight thread managed by go scheduler.

1) Threads are managed by the Operating System, while Goroutines are managed by the Go runtime.

2) Goroutine is much lighter than a thread. One thread takes around 1MB while one goroutine only takes around 2KB.

3) Threads are hard to scale. Running even 1000 threads is very difficult, and your CPU will start to choke. But Goroutines are a lot scalable. One program can even have 100k+ goroutines, and it will take less CPU because the Go runtime schedules and manages goroutines efficiently.

The Communicating Sequential Processes (CSP) model is a key concept in Golang's concurrency design. It allows developers to write independent tasks that communicate over channels, rather than manually managing synchronization with locks

The Go philosophy — “Do not communicate by sharing memory; instead, share memory by communicating” — represents a paradigm shift in how we handle concurrent programming

there are two types of channels:
1) unbuffered channel
2) buffered channel (acts like a queue)

following the video: https://youtu.be/tgGNwG_UxFo?si=JkJPsyaxkToXdkFG

credits: https://www.youtube.com/@sriniously