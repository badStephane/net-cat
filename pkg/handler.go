package pkg

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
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

func getName(conn net.Conn, flag int) string {
	if flag == 1 {
		fmt.Fprintf(conn, "\n[ENTER YOUR NAME]:")
	}
	namereader := bufio.NewReader(conn)
	name, err := namereader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
		deleteUserWithoutName(conn)
	}
	name = strings.TrimSpace(name)
	if len(name) == 0 {
		_, err := fmt.Fprintf(conn, "That name is invalid, try another")
		if err != nil {
			deleteUserWithoutName(conn)
		}
		return getName(conn, 1)
	}
	if !IsDispoName(name) {
		_, err := fmt.Fprintf(conn, "That name is taken, try another")
		if err != nil {
			deleteUserWithoutName(conn)
		}
		return getName(conn, 1)
	} else if !IsValidString(name) {
		_, err := fmt.Fprintf(conn, "That name is invalid, try another")
		if err != nil {
			deleteUserWithoutName(conn)
		}
		return getName(conn, 1)
<<<<<<< HEAD
	} else if len(name) > 27 {
=======
	} else if len(name) > 25 {
>>>>>>> 281a656f1be2404e8a28481d459cd3d506fa1c8e
		_, err := fmt.Fprintf(conn, "That name is too long, try another")
		if err != nil {
			deleteUserWithoutName(conn)
		}
		return getName(conn, 1)
	}
	return name

}

func HandleConn(conn net.Conn) {
	defer conn.Close()

	content, err := os.OpenFile("./files/Welcome.txt", os.O_CREATE, 0o755)
	if err != nil {
		log.Println(err)
	}
	logo, err := io.ReadAll(content)
	if err != nil {
		log.Println(err)
	}
	_, err = fmt.Fprintf(conn, "Welcome to TCP-Chat!\n%s", logo)
	if err != nil {
		deleteUserWithoutName(conn)
		return
	}
	_, err = fmt.Fprintf(conn, "\n[ENTER YOUR NAME]:")
	if err != nil {
		deleteUserWithoutName(conn)
		return
	}
	name := getName(conn, 0)
	// Log client connection
	log.Printf("Connection established with: %s", name)
	GiveHistory(conn)

	mu.Lock()
	clients[conn.RemoteAddr().String()] = client{name, conn}
	mu.Unlock()

	messages <- NewMessage(name+" has joined our server...", conn)
	fmt.Fprintf(conn, CurrentTime()+"["+name+"]: ")
	input := bufio.NewScanner(conn)
	for input.Scan() {
		_, err = fmt.Fprint(conn, CurrentTime()+"["+name+"]: ")
		if err != nil {
			deleteUser(name, conn)
			return
		}
		mu.Lock()
		txt := input.Text()
		txt = strings.TrimSpace(txt)
		if IsValidString(txt) && IsValidTxt(txt) {
			messages <- NewMessage(CurrentTime()+"["+name+"]: "+input.Text(), conn)
			msg := NewMessage(CurrentTime()+"["+name+"]: "+input.Text(), conn)
			// Log custom messages
			log.Printf("Custom log message: %s", msg)

		}
		mu.Unlock()
	}
	deleteUser(name, conn)
}

func IsDispoName(name string) bool {
	mu.Lock()
	for _, client := range clients {
		if strings.ToLower(name) == strings.ToLower(client.Name) {
			mu.Unlock()
			return false
		}
	}
	mu.Unlock()
	return true
}

func IsValidString(name string) bool {
	// Remove trailing newline character, if present
	name = strings.TrimSuffix(name, "\n")

	for _, ch := range name {
		// Check if the character is within the allowed range
		if !(ch >= '\u0400' && ch <= '\u04FF' || ch >= '\u0020' && ch <= '\u007F') {
			return false
		}
	}
	return true
}

func deleteUserWithoutName(conn net.Conn) {
	mu.Lock()
	NumberOfClients--
	delete(clients, conn.RemoteAddr().String())
	mu.Unlock()
}

func deleteUser(name string, conn net.Conn) {
	messages <- NewMessage(name+" left our server...", conn)
	// Log client disconnection
	log.Printf("Connection closed with: %s", name)
	mu.Lock()
	NumberOfClients--
	delete(clients, conn.RemoteAddr().String())
	mu.Unlock()
}

func IsValidTxt(text string) bool {
	var count int
	for _, v := range text {
		if v == '\n' || v == ' ' || v == '\t' {
			count++
		}
	}
	if count == len(text) {
		return false
	}
	return true
}

func NewMessage(text string, conn net.Conn) message {
	addr := conn.RemoteAddr().String()
	return message{
		Text:    text,
		Address: addr,
	}
}

func CurrentTime() string {
	return "[" + time.Now().Format("2006-01-02 15:04:05") + "]"
}
