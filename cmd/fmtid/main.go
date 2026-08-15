package main

import (
	"fmt"

	"example.com/bytepool/internal/fmtid"
)

func main() {
	fmt.Println(string(fmtid.FormatID(1)))
	fmt.Println(string(fmtid.FormatID(2)))
}
