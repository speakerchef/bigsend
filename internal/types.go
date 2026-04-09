package internal

import (
	"net"
	"sync"
)

type UserConnections struct {
	ClientConn net.Conn
	IsGlobal   bool
	RecipiConn net.Conn
	RecipiName string
}

type ServerMetaData struct {
	Connections map[string]*UserConnections
	Mu          sync.Mutex
}
