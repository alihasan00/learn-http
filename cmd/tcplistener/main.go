package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func getLinesChannel(file io.ReadCloser) <-chan string {
	ch := make(chan string)
	go func() {
		lineStr := ""

		for {
			buf := make([]byte, 8)
			n, err := file.Read(buf)

			if err == io.EOF {
				if lineStr != "" {
					ch <- lineStr
				}
				close(ch)
				break
			}

			if err != nil {
				close(ch)
				panic(err)
			}

			chunk := string(buf[:n])
			parts := strings.Split(chunk, "\n")

			// print all complete lines
			for i := 0; i < len(parts)-1; i++ {
				chanStr := lineStr + parts[i]
				ch <- chanStr
				lineStr = ""
			}

			// carry the partial tail
			lineStr += parts[len(parts)-1]
		}
	}()
	return ch
}

func main() {
	// file, err := os.Open("messages.txt")

	// defer file.Close()

	ln, err := net.Listen("tcp", ":42069")

	if err != nil {
		log.Fatalf("could not open %s: %v", "messages.txt", err)
	}

	for {
		conn, err := ln.Accept()
		fmt.Println("connection has been accepted.")
		if err != nil {
			log.Fatalf("could not open %s: %v", "messages.txt", err)
			break
		}
		lines := getLinesChannel(conn)

		for line := range lines {
			fmt.Printf("read: %s\n", line)
		}
	}
	fmt.Println("Channel is closed!")
}
