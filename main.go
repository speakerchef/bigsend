package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func connHandler(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Were here")
	for {
		reader := bufio.NewReader(conn)
		msg, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Read error:", err)
		}

		res := fmt.Sprint("MSG: ", msg)
		_, err = conn.Write([]byte(res))
		if err != nil {
			log.Fatal("Write error:", err)
		}
	}
}

func main() {
	const port = 8080

	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		log.Fatalf("Error listening on port: %v; Msg: %v", port, err.Error())
	}
	defer listener.Close()
	fmt.Println("Were here at listener")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error: Unable to accept connection; Msg: ", err.Error())
		}
		go connHandler(conn)
	}
}
