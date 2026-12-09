package main

type Node133 struct {
	Val       int
	Neighbors []*Node133
}

func cloneGraph(node *Node133) *Node133 {
	m := map[int]*Node133{}
	return deepCopy(node, m)
}

func deepCopy(node *Node133, m map[int]*Node133) *Node133 {
	if node == nil {
		return nil
	}
	if v, ok := m[node.Val]; ok {
		return v
	}

	n := &Node133{
		Val:       node.Val,
		Neighbors: make([]*Node133, 0, len(node.Neighbors)),
	}

	m[node.Val] = n

	for _, v := range node.Neighbors {
		nc := deepCopy(v, m)
		n.Neighbors = append(n.Neighbors, nc)
	}

	return n
}
