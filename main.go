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

	flag.StringVar(&server, "r", "127.0.0.1", "remote IP to dial")
	flag.StringVar(&port, "p", "7000", "port to dial")
	flag.Parse()

	address := net.JoinHostPort(server, port)
	fmt.Printf("Dialing %v\n", address)

	conn, err := net.Dial("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Println("Connected. Type in text. Hit <enter> to send. ctrl+c to exit.")
	reader := bufio.NewReader(os.Stdin)
	connReader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			log.Fatal(err)
		}

		if len(line) > 0 {
			if _, err := conn.Write(line); err != nil {
				log.Fatal(err)
			}

			response, err := connReader.ReadString('\n')
			if err != nil {
				log.Fatal(err)
			}

			fmt.Print("> ", response)
		}

		if errors.Is(err, io.EOF) {
			return
		}
	}
}
