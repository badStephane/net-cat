package pkg

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func welcomeMessage(conn net.Conn) {
	content, err := os.ReadFile("./Welcome.txt")
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Fprint(conn, strings.TrimSuffix(string(content), "\n"))
}

func readLine(conn net.Conn) (string, error) {

}
