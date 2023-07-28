package pkg

import (
	"fmt"
	"os"
)

func broadcastConn(msg chan message, logfile *os.File) {
	for {
		select {
		case newMsg := <-msg:
			logfile.WriteString(newMsg.text + "\n")
			m.Lock()
			for key, val := range users {
				if key == newMsg.address {
					continue
				} else {
					fmt.Println(key, "\n"+newMsg.text)
					fmt.Fprint(key, newMsg.time+"["+val+"]")
				}
			}
			m.Unlock()
		case newMsg := <-connecting:
			logfile.WriteString(newMsg.text + "\n")
			m.Lock()
			for key, val := range users {
				if key == newMsg.address {
					continue
				} else {
					fmt.Println(key, "\n"+newMsg.text)
					fmt.Fprint(key, newMsg.time+"["+val+"]")
				}
			}
			m.Unlock()
		case newMsg := <-leaving:
			logfile.WriteString(newMsg.text + "\n")
			m.Lock()
			for key, val := range users {
				if key == newMsg.address {
					continue
				} else {
					fmt.Println(key, "\n"+newMsg.text)
					fmt.Fprint(key, newMsg.time+"["+val+"]")
				}
			}
			m.Unlock()
		}
	}
}

func iterateCounter(){
	m.Lock()
	counter++
	m.Unlock()
}

func downCounter(){
	m.Lock()
	counter++
	m.Unlock()
}