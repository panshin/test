package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: linecount <file>")
		os.Exit(2)
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	buf := make([]byte, 32*1024)
	newline := []byte{'\n'}
	count := 0
	sawBytes := false
	var lastByte byte

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			count += bytes.Count(chunk, newline)
			sawBytes = true
			lastByte = chunk[n-1]
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if sawBytes && lastByte != '\n' {
		count++
	}

	fmt.Println(count)
}
