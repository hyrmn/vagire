package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func main() {
	var server string
	var port string

	flag.StringVar(&server, "r", "127.0.0.1", "The default remote IP to dial")
	flag.StringVar(&port, "p", "7000", "The default port to dial")
	flag.Parse()

	address := fmt.Sprintf("%v:%v", server, port)
	fmt.Printf("Dialing %v\n", address)

	conn, err := net.Dial("tcp", address)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("Connected. Type in text. Hit <enter> to send. ctrl+c to exit.")
	reader := bufio.NewReader(os.Stdin)
	connReader := bufio.NewReader(conn)

	for {
		// Read in a line from stdin
		line, err := reader.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			log.Fatal(err)
		}

		if len(line) > 0 {
			// send it to the echo server
			if _, err := conn.Write(line); err != nil {
				log.Fatal(err)
			}

			// read in the line of response from the echo server
			response, err := connReader.ReadString('\n')
			if err != nil {
				log.Fatal(err)
			}

			fmt.Printf("> %v", response)
		}

		// Exit cleanly when stdin is closed (e.g. piped input is done)
		if errors.Is(err, io.EOF) {
			return
		}
	}
}
