package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
)

type Edge struct {
	u int
	v int
}

type NodeMsg struct {
	val float64
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var n, m, k int
	if _, err := fmt.Fscan(in, &n, &m, &k); err != nil {
		return
	}

	x := make([]float64, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &x[i])
	}

	edges := make([]Edge, 0, m)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Fscan(in, &u, &v)
		if u >= 0 && u < n && v >= 0 && v < n {
			edges = append(edges, Edge{u: u, v: v})
		}
	}

	if n == 0 {
		return
	}

	chans := make([]chan NodeMsg, n)
	for i := 0; i < n; i++ {
		chans[i] = make(chan NodeMsg, 2)
	}

	rng := rand.New(rand.NewSource(1))

	if len(edges) > 0 {
		for iter := 0; iter < k; iter++ {
			e := edges[rng.Intn(len(edges))]
			i, j := e.u, e.v

			chans[i] <- NodeMsg{val: x[j]}
			chans[j] <- NodeMsg{val: x[i]}

			msgForI := <-chans[i]
			msgForJ := <-chans[j]

			if i == j {
				x[i] = (x[i] + msgForI.val) / 2.0
			} else {
				x[i] = (x[i] + msgForI.val) / 2.0
				x[j] = (x[j] + msgForJ.val) / 2.0
			}
		}
	}

	const eps = 1e-4
	minVal, maxVal := x[0], x[0]
	for i := 1; i < n; i++ {
		if x[i] < minVal {
			minVal = x[i]
		}
		if x[i] > maxVal {
			maxVal = x[i]
		}
	}

	if math.Abs(maxVal-minVal) <= eps {
		fmt.Printf("Consens: %.4f\n", x[0])
	} else {
		for i := 0; i < n; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", x[i])
		}
		fmt.Println()
	}
}