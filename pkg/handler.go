package pkg

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

var (
	mu              sync.Mutex
	clients         = make(map[string]client)
	NumberOfClients = 0
	messages        = make(chan message)
	OldMessages     = []string{}
)

type client struct {
	Name string
	Conn net.Conn
}

type message struct {
	Name    string
	Text    string
	Address string
}

func getName(conn net.Conn, flag int) {
	if flag == 1 {
		fmt.Fprintf(conn, "\n[ENTER YOUR NAME]:")
	}
	namereader := bufio.NewReader(conn)
	name, err := namereader.ReadString('\n')

}

func deleteUserWithoutName(conn net.Conn) {
	mu.Lock()
	NumberOfClients--
	delete(clients, conn.RemoteAddr().String())
	mu.Unlock()
}

func deleteUser(name string, conn net.Conn) {
	messages <- NewMessage(name+" left our server", conn)
	mu.Lock()
	NumberOfClients--
	delete(clients, conn.RemoteAddr().String())
	mu.Unlock()
}

func NewMessage(text string, conn net.Conn) message {
	addr := conn.RemoteAddr().String()
	return message{
		Text:    text,
		Address: addr,
	}
}
