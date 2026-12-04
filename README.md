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

following the video: https://youtu.be/tgGNwG_UxFo?si=JkJPsyaxkToXdkFG

credits: https://www.youtube.com/@sriniously