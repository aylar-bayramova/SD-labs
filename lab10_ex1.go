package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

type Message struct {
	From int
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var n, m, s int
	if _, err := fmt.Fscan(in, &n, &m, &s); err != nil {
		return
	}

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Fscan(in, &u, &v)
		if u >= 0 && u < n && v >= 0 && v < n && u != v {
			adj[u] = append(adj[u], v)
			adj[v] = append(adj[v], u)
		}
	}

	if n <= 1 {
		fmt.Println(0)
		fmt.Println(0)
		return
	}

	state := make([]bool, n)
	infectedCount := 0
	if s >= 0 && s < n {
		state[s] = true
		infectedCount = 1
	}

	chans := make([]chan Message, n)
	for i := 0; i < n; i++ {
		chans[i] = make(chan Message, n)
	}

	rng := rand.New(rand.NewSource(1))
	rounds := 0
	totalPush := 0

	for infectedCount < n {
		rounds++

		var senders []int
		for i := 0; i < n; i++ {
			if state[i] && len(adj[i]) > 0 {
				senders = append(senders, i)
			}
		}

		for _, u := range senders {
			v := adj[u][rng.Intn(len(adj[u]))]
			chans[v] <- Message{From: u}
			totalPush++
		}

		for i := 0; i < n; i++ {
			for {
				select {
				case <-chans[i]:
					if !state[i] {
						state[i] = true
						infectedCount++
					}
				default:
					goto nextNode
				}
			}
		nextNode:
		}
	}

	fmt.Println(rounds)
	fmt.Println(totalPush)
}