package main

import (
	"fmt"
	"log"
	"net"

	h "github.com/speakerchef/bigsend/internal"
)

const port = 8080

func main() {
	md := h.ServerMetaData{
		Connections: make(map[string]*h.UserConnections),
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		log.Fatalf("Error listening on port: %v; Msg: %v", port, err.Error())
	}
	defer listener.Close()

	// Accept unlimited Connections and spawn goroutines to handle
	h.HandleClients(listener, &md)
}
