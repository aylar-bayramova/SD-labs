package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type OpKind int

const (
	OpIns OpKind = iota
	OpDel
)

type Op struct {
	Kind     OpKind
	Pos      int
	Char     rune
	ClientID int
}

type Message struct {
	Op     Op
	Sender int
}

type Client struct {
	ID      int
	Doc     []rune
	Buf     []Op
	InChan  chan Message
	OutChan chan Message
}

func insertRune(doc []rune, pos int, ch rune) []rune {
	if pos < 0 {
		pos = 0
	}
	if pos > len(doc) {
		pos = len(doc)
	}
	doc = append(doc, 0)
	copy(doc[pos+1:], doc[pos:])
	doc[pos] = ch
	return doc
}

func deleteRune(doc []rune, pos int) []rune {
	if pos >= 0 && pos < len(doc) {
		copy(doc[pos:], doc[pos+1:])
		doc = doc[:len(doc)-1]
	}
	return doc
}

func transform(op Op, local Op) (Op, bool) {
	res := op
	if op.Kind == OpIns {
		if local.Kind == OpIns {
			if local.Pos < op.Pos || (local.Pos == op.Pos && local.ClientID < op.ClientID) {
				res.Pos++
			}
		} else if local.Kind == OpDel && local.Pos < op.Pos {
			res.Pos--
		}
	} else {
		if local.Kind == OpIns {
			if local.Pos <= op.Pos {
				res.Pos++
			}
		} else if local.Kind == OpDel {
			if local.Pos < op.Pos {
				res.Pos--
			} else if local.Pos == op.Pos {
				return res, false
			}
		}
	}
	if res.Pos < 0 {
		res.Pos = 0
	}
	return res, true
}

func (c *Client) localOp(op Op) {
	if op.Kind == OpIns {
		c.Doc = insertRune(c.Doc, op.Pos, op.Char)
	} else {
		c.Doc = deleteRune(c.Doc, op.Pos)
	}
	c.Buf = append(c.Buf, op)
}

func (c *Client) remoteOp(op Op) {
	curr := op
	for _, b := range c.Buf {
		var ok bool
		curr, ok = transform(curr, b)
		if !ok {
			return
		}
	}
	if curr.Kind == OpIns {
		c.Doc = insertRune(c.Doc, curr.Pos, curr.Char)
	} else {
		c.Doc = deleteRune(c.Doc, curr.Pos)
	}
}

type Server struct {
	Doc     []rune
	InChans []chan Message
}

func (s *Server) handle(msg Message) {
	if msg.Op.Kind == OpIns {
		s.Doc = insertRune(s.Doc, msg.Op.Pos, msg.Op.Char)
	} else {
		s.Doc = deleteRune(s.Doc, msg.Op.Pos)
	}
	for id, ch := range s.InChans {
		if id != msg.Sender {
			ch <- msg
		}
	}
}

func syncClients(clients []*Client, server *Server) {
	for id, c := range clients {
		for _, op := range c.Buf {
			c.OutChan <- Message{Op: op, Sender: id}
			msg := <-c.OutChan
			server.handle(msg)
			for otherID, other := range clients {
				if otherID != id {
					select {
					case in := <-other.InChan:
						other.remoteOp(in.Op)
					default:
					}
				}
			}
		}
		c.Buf = c.Buf[:0]
	}
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Split(bufio.ScanWords)
	next := func() string {
		if !sc.Scan() {
			return ""
		}
		return sc.Text()
	}

	nStr, mStr := next(), next()
	if nStr == "" || mStr == "" {
		return
	}
	n, _ := strconv.Atoi(nStr)
	m, _ := strconv.Atoi(mStr)

	server := &Server{
		Doc:     []rune{},
		InChans: make([]chan Message, n),
	}
	clients := make([]*Client, n)
	for i := 0; i < n; i++ {
		server.InChans[i] = make(chan Message, 64)
		clients[i] = &Client{
			ID:      i,
			Doc:     []rune{},
			Buf:     []Op{},
			InChan:  server.InChans[i],
			OutChan: make(chan Message, 64),
		}
	}

	for i := 0; i < m; i++ {
		switch next() {
		case "INS":
			id, _ := strconv.Atoi(next())
			pos, _ := strconv.Atoi(next())
			chStr := next()
			if len(chStr) > 0 {
				clients[id].localOp(Op{Kind: OpIns, Pos: pos, Char: []rune(chStr)[0], ClientID: id})
			}
		case "DEL":
			id, _ := strconv.Atoi(next())
			pos, _ := strconv.Atoi(next())
			clients[id].localOp(Op{Kind: OpDel, Pos: pos, ClientID: id})
		case "READ":
			id, _ := strconv.Atoi(next())
			fmt.Printf("\"%s\"\n", string(clients[id].Doc))
		case "SYNC":
			syncClients(clients, server)
		}
	}
}