package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Message struct {
	Type   string
	NodeID int
	Val    int
	Reply  chan int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}

	header := strings.Fields(scanner.Text())
	if len(header) < 2 {
		return
	}
	n, _ := strconv.Atoi(header[0])
	m, _ := strconv.Atoi(header[1])

	channels := make([]chan Message, n)
	localCopies := make([]int, n)

	for i := 0; i < n; i++ {
		channels[i] = make(chan Message, 100)
		go nodeRoutine(i, n, channels, localCopies)
	}

	for i := 0; i < m; i++ {
		if !scanner.Scan() {
			break
		}
		line := strings.Fields(scanner.Text())
		if len(line) == 0 {
			i--
			continue
		}

		opType := line[0]
		nodeID, _ := strconv.Atoi(line[1])
		replyChan := make(chan int)

		if opType == "R" {
			channels[nodeID] <- Message{Type: "R", NodeID: nodeID, Reply: replyChan}
			fmt.Println(<-replyChan)
		} else if opType == "W" {
			val, _ := strconv.Atoi(line[2])
			channels[nodeID] <- Message{Type: "W", NodeID: nodeID, Val: val, Reply: replyChan}
			<-replyChan
		}
	}
}

func nodeRoutine(id int, n int, channels []chan Message, localCopies []int) {
	for {
		msg := <-channels[id]
		if msg.Type == "R" {
			msg.Reply <- localCopies[id]
		} else if msg.Type == "W" {
			if id != 0 {
				channels[0] <- Message{Type: "FORWARD_W", NodeID: id, Val: msg.Val, Reply: msg.Reply}
			} else {
				localCopies[0] = msg.Val
				for i := 1; i < n; i++ {
					channels[i] <- Message{Type: "UPDATE", Val: msg.Val}
				}
				msg.Reply <- 1
			}
		} else if msg.Type == "FORWARD_W" {
			localCopies[0] = msg.Val
			for i := 1; i < n; i++ {
				channels[i] <- Message{Type: "UPDATE", Val: msg.Val}
			}
			msg.Reply <- 1
		} else if msg.Type == "UPDATE" {
			localCopies[id] = msg.Val
		}
	}
}