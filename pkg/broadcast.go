package pkg

import (
	"fmt"
	"net"
)

func Broadcaster() {
	for {
		select {
		case msg := <-messages:
			OldMessages = append(OldMessages, msg.Text)
			mu.Lock()
			for _, client := range clients {
				if msg.Address == client.Conn.RemoteAddr().String() {
					continue
				}
				fmt.Fprintf(client.Conn, "\n\033[1A\033[K"+msg.Text+"\n"+CurrentTime()+"["+client.Name+"]: ")
			}
			mu.Unlock()
		}
	}
}

func GiveHistory(conn net.Conn) {
	mu.Lock()
	for _, msg := range OldMessages {
		fmt.Fprintf(conn, msg+"\n")
	}
	mu.Unlock()
}
