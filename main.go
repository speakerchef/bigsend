package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

type UserConnections struct {
	clientConn net.Conn
	isGlobal   bool
	recipiConn net.Conn
	recipiName string
}

type ServerMetaData struct {
	connections map[string]*UserConnections
	mu          sync.Mutex
}

const port = 8080

func handleExit(md *ServerMetaData, userName string) {
	md.mu.Lock()
	md.connections[userName].clientConn.Write([]byte("Closing session...\n"))
	md.connections[userName].clientConn.Close()
	delete(md.connections, userName)
	md.mu.Unlock()
}

// Handle inline commands like '/quit'
func handleCmd(msg *string, md *ServerMetaData, userName string) bool {
	switch *msg {
	case "/quit", "/q":
		{
			log.Printf("Exiting session for user '%v'\n", userName)
			handleExit(md, userName)
			*msg = ""
			return false
		}

	case "/help":
		{
			md.mu.Lock()
			_, herr := md.connections[userName].clientConn.Write(
				[]byte("Commands:\n  Quit: '/quit' or '/q'\n  DM: '/dm'\n  Leave DM: '/leave'\n"),
			)
			md.mu.Unlock()

			if herr != nil {
				log.Println("Error printing help: Msg: ", herr.Error())
				log.Printf("Exiting session for user '%v'\n", userName)
				return true
			}
			*msg = ""
			return true
		}
	case "/dm":
		{
			md.mu.Lock()
			md.connections[userName].clientConn.Write(
				[]byte("Please enter the UserName of the intended recipient:\n >> "),
			)
			md.mu.Unlock()

			reader := bufio.NewReader(md.connections[userName].clientConn)
			userToConnect, rdErr := reader.ReadString('\n')
			if rdErr != nil {
				log.Printf("Exiting session for user '%v'\n", userName)
				handleExit(md, userName)
				return false
			}
			userToConnect = strings.TrimSpace(userToConnect)
			md.mu.Lock()
			md.connections[userName].clientConn.Write(
				[]byte("Pending acceptance...\n"),
			)
			md.mu.Unlock()

			if userConns, exists := md.connections[userToConnect]; !exists {
				errMsg := fmt.Sprintf("Error: Unknown recipient `%v`\n", userToConnect)
				md.mu.Lock()
				md.connections[userName].clientConn.Write([]byte(errMsg))
				md.mu.Unlock()
				*msg = ""

				return true
			} else {
				md.mu.Lock()
				md.connections[userName].recipiConn = userConns.clientConn
				md.connections[userName].recipiName = userToConnect
				md.connections[userToConnect].recipiConn = md.connections[userName].clientConn
				md.connections[userToConnect].recipiName = userName
				md.connections[userName].clientConn.Write(
					[]byte(fmt.Sprintf("Request sent to %v!\n", userToConnect)),
				)
				md.connections[userToConnect].clientConn.Write(
					[]byte(fmt.Sprintf("\n[You received a DM request from '%v']; Type `/accept` or `/decline`: ", userToConnect)),
				)
				md.mu.Unlock()
				*msg = ""
				return true
			}
		}
	case "/leave":
		{
			md.mu.Lock()
			md.connections[userName].isGlobal = true
			md.connections[md.connections[userName].recipiName].isGlobal = true
			md.connections[userName].clientConn.Write([]byte("Leaving DMs...\n"))
			md.connections[md.connections[userName].recipiName].clientConn.Write([]byte("Leaving DMs...\n"))
			md.mu.Unlock()
			*msg = ""
			return true
		}

	// Can be used to resume your last DM
	case "/accept":
		{
			if md.connections[userName].isGlobal {
				md.connections[userName].isGlobal = false
				md.connections[md.connections[userName].recipiName].isGlobal = false
				md.connections[md.connections[userName].recipiName].
					clientConn.Write([]byte("Accepted!\n"))
			} else {
				md.connections[userName].
					clientConn.Write([]byte("You already accepted this request!\n"))
			}
			*msg = ""
			return true
		}
	case "/decline":
		{
			if md.connections[md.connections[userName].recipiName].isGlobal {
				md.connections[md.connections[userName].recipiName].
					clientConn.Write([]byte("Declined.\n"))
			}
			*msg = ""
			return true
		}
	}
	return true
}

func sendMessage(msg string, md *ServerMetaData, userToWrite string,
	mainUser string, conn net.Conn,
) {
	clrLine := "\r\033[K"
	mainMsg := fmt.Sprintf("%v: %v\n", mainUser, msg)
	msgSelf := fmt.Sprintf("%v (You): %v\n", mainUser, msg)
	_, clrErr := conn.Write([]byte(clrLine))

	if userToWrite == mainUser {
		_, wrtErr := conn.Write([]byte(msgSelf))
		if wrtErr != nil {
			log.Println("Write error:", wrtErr.Error())
			log.Printf("Exiting session for user '%v'\n", mainUser)
			handleExit(md, mainUser)
			return
		}
	} else {
		_, wrtErr := conn.Write([]byte(mainMsg))
		if wrtErr != nil {
			log.Println("Write error:", wrtErr.Error())
			log.Printf("Exiting session for user '%v'\n", mainUser)
			handleExit(md, mainUser)
			return
		}
	}

	if clrErr != nil {
		log.Println("Write error:", clrErr.Error())
		log.Printf("Exiting session for user '%v'\n", mainUser)
		handleExit(md, mainUser)
		return
	}

	var promptErr error
	if !md.connections[mainUser].isGlobal {
		_, promptErr = conn.Write([]byte("DM >> "))
	} else {
		_, promptErr = conn.Write([]byte("Global >> "))
	}
	if promptErr != nil {
		log.Println("Read error(inner prompt):", promptErr.Error())
		log.Printf("Exiting session for user '%v'\n", mainUser)
		handleExit(md, mainUser)
		return
	}

	if !md.connections[mainUser].isGlobal {
		_, promptErr := md.connections[mainUser].
			clientConn.Write([]byte("DM >> "))
		if promptErr != nil {
			log.Println("Read error(inner prompt):", promptErr.Error())
			log.Printf("Exiting session for user '%v'\n", mainUser)
			handleExit(md, mainUser)
			return
		}
	}
}

// Reads client stdin and prints to client stdout
func connHandler(userName string, md *ServerMetaData) {
	reader := bufio.NewReader(md.connections[userName].clientConn)

	_, promptErr := md.connections[userName].
		clientConn.Write([]byte("Enter Message >> "))
	if promptErr != nil {
		log.Println("Read error(prompt):", promptErr.Error())
		handleExit(md, userName)
		return
	}

	for {

		msg, rdErr := reader.ReadString('\n')
		msg = strings.TrimSpace(msg)
		if rdErr != nil {
			log.Println("Read error: Msg: ", rdErr.Error())
			log.Printf("Exiting session for user '%v'\n", userName)
			handleExit(md, userName)
			return
		}

		if !handleCmd(&msg, md, userName) {
			return
		}

		// send msg
		if len(msg) == 0 {
			continue
		}
		md.mu.Lock()

		// Direct message
		if !md.connections[userName].isGlobal {
			sendMessage(msg, md,
				md.connections[userName].recipiName, userName,
				md.connections[userName].recipiConn)
		} else {
			// Global message room
			for user, userConn := range md.connections {
				sendMessage(msg, md, user, userName, userConn.clientConn)
			}
		}
		md.mu.Unlock()
	}
}

func handleClients(listener net.Listener, md *ServerMetaData) {
	for {

		conn, err := listener.Accept()
		if err != nil {
			log.Println(
				"Error: Unable to accept connection; Msg: ", err.Error(),
			)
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
			return
		}
		userName = strings.TrimSpace(userName)

		// Check if user exists
		_, exists := md.connections[userName]
		if exists {
			log.Printf("Error: User `%v` already exists\n", userName)
			_ = conn.Close()
		} else {
			md.mu.Lock()
			md.connections[userName] = &UserConnections{
				isGlobal:   true,
				clientConn: conn,
			}
			md.mu.Unlock()

			log.Printf("Accepted user %v \n", userName)

			go connHandler(userName, md)
		}

	}
}

func main() {
	md := ServerMetaData{
		connections: make(map[string]*UserConnections),
	}

	listener, err := net.Listen(
		"tcp", fmt.Sprintf(":%v", port),
	)
	if err != nil {
		log.Fatalf("Error listening on port: %v; Msg: %v", port, err.Error())
	}
	defer listener.Close()

	// Accept unlimited connections and spawn goroutines to handle
	handleClients(listener, &md)
}
