package pkg

import (
	"fmt"
	"log"
	"net"
)

func RunServer(args []string) {
	var port string
	if len(args) == 1 {
		port = "8989"
	}
	if len(args) == 2 {
		if portChecker(args[1]) {
			port = args[1]
		} else {
			log.Println("Invalid port.")
			return
		}
	}
	if len(args) > 2 {
		fmt.Println("[USAGE]: go run . $port")
		return
	}
	listener, err := net.Listen("tcp", "localhost:"+port)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("The server is runnin' on localhost:" + port)
	defer listener.Close()
	go Broadcaster()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		mu.Lock()
		if NumberOfClients > 9 {
			fmt.Fprintf(conn, "Server is full, try again later")
			conn.Close()
		} else {
			NumberOfClients++
			go HandleConn(conn)
		}
		mu.Unlock()
	}
}

func portChecker(arg string) bool {
	if len(arg) < 1 || len(arg) > 5 {
		return false
	}

	for _, ch := range arg {
		if ch < '0' || ch > '9' {
			return false
		}
	}

	port := 0
	for i := 0; i < len(arg); i++ {
		port = port*10 + int(arg[i]-'0')
	}

	return port >= 1024 && port <= 65535
}
