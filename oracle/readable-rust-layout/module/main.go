package main
import (
 "fmt"
 a "example.invalid/readability/left/shared"
 b "example.invalid/readability/right/shared"
 "example.invalid/readability/service"
)
func main(){fmt.Println(a.Value(),b.Value(),service.Combine(4))}
