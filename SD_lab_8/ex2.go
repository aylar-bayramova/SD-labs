package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type NodeMsg struct {
	Type  string
	Val   int
	Reply chan int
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

	currentPrimary := 0
	localCopies := make([]int, n)
	channels := make([]chan NodeMsg, n)

	for i := 0; i < n; i++ {
		channels[i] = make(chan NodeMsg, 100)
		go func(id int) {
			for {
				msg := <-channels[id]
				switch msg.Type {
				case "R":
					msg.Reply <- localCopies[id]
				case "W":
					localCopies[id] = msg.Val
					msg.Reply <- 1
				case "SYNC_PROP":
					localCopies[id] = msg.Val
					msg.Reply <- 1
				}
			}
		}(i)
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

		cmd := line[0]
		if cmd == "SYNC" {
			replyChan := make(chan int)
			channels[currentPrimary] <- NodeMsg{Type: "R", Reply: replyChan}
			primaryVal := <-replyChan

			for j := 0; j < n; j++ {
				if j != currentPrimary {
					channels[j] <- NodeMsg{Type: "SYNC_PROP", Val: primaryVal, Reply: replyChan}
					<-replyChan
				}
			}
			continue
		}

		nodeID, _ := strconv.Atoi(line[1])
		replyChan := make(chan int)

		if cmd == "R" {
			channels[nodeID] <- NodeMsg{Type: "R", Reply: replyChan}
			fmt.Println(<-replyChan)
		} else if cmd == "W" {
			val, _ := strconv.Atoi(line[2])
			if nodeID != currentPrimary {
				currentPrimary = nodeID
			}
			channels[nodeID] <- NodeMsg{Type: "W", Val: val, Reply: replyChan}
			<-replyChan
		}
	}
}