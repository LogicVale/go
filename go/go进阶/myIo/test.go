package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	newFile, err := os.Create("copy_test2.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer newFile.Close()

	file, ferr := os.Open("test2.txt")
	if ferr != nil {
		fmt.Println(err)
		return
	}

	defer file.Close()

	reader := bufio.NewReader(file)
	writer := bufio.NewWriter(newFile)

	io.Copy(writer, reader)
}
