package main

import "fmt"

func main() {
    n := 2
    switch n {
    case 1:
        fmt.Println("Один")
    case 2:
        fmt.Println("Два")
        break // Здесь break избыточен (switch и так завершается)
    case 3:
        fmt.Println("Три")
    }
}