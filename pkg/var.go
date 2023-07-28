package pkg

import (
	"net"
	"os"
	"sync"
)

type message struct{
	text string
	address net.Conn
	time string
}

var (
	users      = make(map[net.Conn]string, 10)
	m          sync.Mutex
	counter    = 0
	msg        = make(chan message)
	leaving    = make(chan message)
	connecting = make(chan message)
)

var fileName *os.File

