// Package internal: Handlers and utility functions
package internal

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

func HandleExit(md *ServerMetaData, userName string) {
	md.Mu.Lock()
	md.Connections[userName].ClientConn.Write([]byte("Closing session...\n"))
	md.Connections[userName].ClientConn.Close()
	delete(md.Connections, userName)
	md.Mu.Unlock()
}

// HandleCmd : Handle inline commands like '/quit'
func HandleCmd(msg *string, md *ServerMetaData, userName string) bool {
	switch *msg {
	case "/quit", "/q":
		{
			log.Printf("Exiting session for user '%v'\n", userName)
			HandleExit(md, userName)
			*msg = ""
			return false
		}

	case "/help":
		{
			md.Mu.Lock()
			_, herr := md.Connections[userName].ClientConn.Write(
				[]byte("Commands:\n  Quit: '/quit' or '/q'\n  DM: '/dm'\n  Leave DM: '/leave'\n"),
			)
			md.Mu.Unlock()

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
			md.Mu.Lock()
			md.Connections[userName].ClientConn.Write(
				[]byte("Please enter the UserName of the intended Recipient:\n >> "),
			)
			md.Mu.Unlock()

			reader := bufio.NewReader(md.Connections[userName].ClientConn)
			userToConnect, rdErr := reader.ReadString('\n')
			if rdErr != nil {
				log.Printf("Exiting session for user '%v'\n", userName)
				HandleExit(md, userName)
				return false
			}
			userToConnect = strings.TrimSpace(userToConnect)
			md.Mu.Lock()
			md.Connections[userName].ClientConn.Write(
				[]byte("Pending acceptance...\n"),
			)
			md.Mu.Unlock()

			if userConns, exists := md.Connections[userToConnect]; exists {
				md.Mu.Lock()
				md.Connections[userName].RecipiConn = userConns.ClientConn
				md.Connections[userName].RecipiName = userToConnect
				md.Connections[userToConnect].RecipiConn = md.Connections[userName].ClientConn
				md.Connections[userToConnect].RecipiName = userName

				md.Connections[userName].ClientConn.Write(
					[]byte(fmt.Sprintf("Request sent to %v!\n", userToConnect)),
				)
				md.Connections[userToConnect].ClientConn.Write(
					[]byte(fmt.Sprintf("\n[You received a DM request from '%v']; Type `/accept` or `/decline`: ", userToConnect)),
				)
				md.Mu.Unlock()
				*msg = ""

				return true
			} else {
				errMsg := fmt.Sprintf("Error: Unknown Recipient `%v`\n", userToConnect)
				md.Mu.Lock()
				md.Connections[userName].ClientConn.Write([]byte(errMsg))
				md.Mu.Unlock()
				*msg = ""

				return true
			}
		}
	case "/leave":
		{
			md.Mu.Lock()
			md.Connections[userName].IsGlobal = true
			md.Connections[md.Connections[userName].RecipiName].IsGlobal = true
			md.Connections[userName].ClientConn.Write([]byte("Leaving DMs...\n"))
			md.Connections[md.Connections[userName].RecipiName].ClientConn.Write([]byte("Leaving DMs...\n"))
			md.Mu.Unlock()
			*msg = ""
			return true
		}

	// Can be used to resume your last DM
	case "/accept":
		{
			if md.Connections[userName].IsGlobal {
				md.Connections[userName].IsGlobal = false
				md.Connections[md.Connections[userName].RecipiName].IsGlobal = false
				md.Connections[md.Connections[userName].RecipiName].
					ClientConn.Write([]byte("Accepted!\n"))
			} else {
				md.Connections[userName].
					ClientConn.Write([]byte("You already accepted this request!\n"))
			}
			*msg = ""
			return true
		}
	case "/decline":
		{
			if md.Connections[md.Connections[userName].RecipiName].IsGlobal {
				md.Connections[md.Connections[userName].RecipiName].
					ClientConn.Write([]byte("Declined.\n"))
			}
			*msg = ""
			return true
		}
	}
	return true
}

// Reads client stdin and sets up global chat or dm through SendMessage
func connHandler(userName string, md *ServerMetaData) {
	reader := bufio.NewReader(md.Connections[userName].ClientConn)

	_, promptErr := md.Connections[userName].
		ClientConn.Write([]byte("Enter Message >> "))
	if promptErr != nil {
		log.Println("Read error(prompt):", promptErr.Error())
		HandleExit(md, userName)
		return
	}

	for {

		msg, rdErr := reader.ReadString('\n')
		msg = strings.TrimSpace(msg)
		if rdErr != nil {
			log.Println("Read error: Msg: ", rdErr.Error())
			log.Printf("Exiting session for user '%v'\n", userName)
			HandleExit(md, userName)
			return
		}

		if !HandleCmd(&msg, md, userName) {
			return
		}

		// send msg
		if len(msg) == 0 {
			continue
		}
		md.Mu.Lock()

		// Direct message
		if !md.Connections[userName].IsGlobal {
			SendMessage(msg, md,
				md.Connections[userName].RecipiName, userName,
				md.Connections[userName].RecipiConn)
		} else {
			// Global message room
			for user, userConn := range md.Connections {
				SendMessage(msg, md, user, userName, userConn.ClientConn)
			}
		}
		md.Mu.Unlock()
	}
}

// HandleClients : Accepts listeners and spawns goroutines on handleConn()
func HandleClients(listener net.Listener, md *ServerMetaData) {
	for {

		conn, err := listener.Accept()
		if err != nil {
			log.Println(
				"Error: Unable to accept Connection; Msg: ", err.Error(),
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
		_, exists := md.Connections[userName]
		if exists {
			log.Printf("Error: User `%v` already exists\n", userName)
			_ = conn.Close()
		} else {
			md.Mu.Lock()
			md.Connections[userName] = &UserConnections{
				IsGlobal:   true,
				ClientConn: conn,
			}
			md.Mu.Unlock()

			log.Printf("Accepted user %v \n", userName)

			go connHandler(userName, md)
		}

	}
}
