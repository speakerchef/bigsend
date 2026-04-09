// Package internal: Handlers and utility functions
package internal

import (
	"fmt"
	"log"
	"net"
)

// SendMessage - a message to a specific user
func SendMessage(msg string, md *ServerMetaData, userToWrite string,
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
			HandleExit(md, mainUser)
			return
		}
	} else {
		_, wrtErr := conn.Write([]byte(mainMsg))
		if wrtErr != nil {
			log.Println("Write error:", wrtErr.Error())
			log.Printf("Exiting session for user '%v'\n", mainUser)
			HandleExit(md, mainUser)
			return
		}
	}

	if clrErr != nil {
		log.Println("Write error:", clrErr.Error())
		log.Printf("Exiting session for user '%v'\n", mainUser)
		HandleExit(md, mainUser)
		return
	}

	var promptErr error
	if !md.Connections[mainUser].IsGlobal {
		_, promptErr = conn.Write([]byte("DM >> "))
	} else {
		_, promptErr = conn.Write([]byte("Global >> "))
	}
	if promptErr != nil {
		log.Println("Read error(inner prompt):", promptErr.Error())
		log.Printf("Exiting session for user '%v'\n", mainUser)
		HandleExit(md, mainUser)
		return
	}

	if !md.Connections[mainUser].IsGlobal {
		_, promptErr := md.Connections[mainUser].
			ClientConn.Write([]byte("DM >> "))
		if promptErr != nil {
			log.Println("Read error(inner prompt):", promptErr.Error())
			log.Printf("Exiting session for user '%v'\n", mainUser)
			HandleExit(md, mainUser)
			return
		}
	}
}
