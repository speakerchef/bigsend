package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

const port = 8080

// Reads client stdin and prints to client stdout
func connHandler(userName string, connections map[string]net.Conn, mu *sync.Mutex) {
	reader := bufio.NewReader(connections[userName])
	clrLine := "\r\033[K"
	_, promptErr := connections[userName].Write([]byte("Enter Message >> "))
	if promptErr != nil {
		log.Fatal("Read error:", promptErr.Error())
	}

	for {

		msg, rdErr := reader.ReadString('\n')
		msg = strings.TrimSpace(msg)
		if rdErr != nil {
			log.Fatal("Read error:", rdErr.Error())
		}

		mainMsg := fmt.Sprintf("%v: %v\n", userName, msg)
		msgSelf := fmt.Sprintf("%v (You): %v\n", userName, msg)

		// send msg
		mu.Lock()
		for user, conn := range connections {

			_, clrErr := conn.Write([]byte(clrLine))
			if user == userName {
				_, wrtErr := conn.Write([]byte(msgSelf))
				if wrtErr != nil {
					log.Fatal("Write error:", wrtErr.Error())
				}
			} else {
				_, wrtErr := conn.Write([]byte(mainMsg))
				if wrtErr != nil {
					log.Fatal("Write error:", wrtErr.Error())
				}
			}

			if clrErr != nil {
				log.Fatal("Write error:", clrErr.Error())
			}

			_, promptErr := conn.Write([]byte("Enter Message >> "))
			if promptErr != nil {
				log.Fatal("Read error:", promptErr.Error())
			}
		}
		mu.Unlock()
	}
}

func handleClients(listener net.Listener, connections *map[string]net.Conn, mu *sync.Mutex) {
	for {

		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error: Unable to accept connection; Msg: ", err.Error())
		}
		_, wrtErr := conn.Write([]byte("Enter a UserName to join: "))
		if wrtErr != nil {
			log.Fatalf("Error prompting username; Msg: %v", err.Error())
		}

		// Read UserName
		rdr := bufio.NewReader(conn)
		userName, rdErr := rdr.ReadString('\n')
		if rdErr != nil || userName == "" {
			log.Println("Error accepting username; Msg: ", err.Error())
			_ = conn.Close()
		}
		userName = strings.TrimSpace(userName)

		// Check if user exists
		_, exists := (*connections)[userName]
		if exists {
			log.Printf("Error: User `%v` already exists\n", userName)
			_ = conn.Close()
		} else {
			mu.Lock()
			(*connections)[userName] = conn
			mu.Unlock()

			log.Printf("Accepted user %v \n", userName)
			go connHandler(userName, (*connections), mu)
		}

	}
}

func main() {
	// { username: connection }
	connections := make(map[string]net.Conn)
	mu := sync.Mutex{}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		log.Fatalf("Error listening on port: %v; Msg: %v", port, err.Error())
	}
	defer listener.Close()

	// Accept unlimited connections and spawn goroutine to handle
	handleClients(listener, &connections, &mu)
}
