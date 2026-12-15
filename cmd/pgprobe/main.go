package main

import (
	"fmt"
)

func VersionMessage() string {
	version := "1.0.0"
	msg := fmt.Sprint("version ", version, " of the application")
	return msg
}

func main() {
	fmt.Println(VersionMessage())

}
