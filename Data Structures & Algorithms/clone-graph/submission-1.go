/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Neighbors []*Node
 * }
 */

func cloneGraph(node *Node) *Node {
	if node == nil {
		return nil
	}
    hm := make(map[*Node]*Node)

	queue := make([]*Node, 0)

	queue = append(queue, node)
	hm[node] = &Node{node.Val, make([]*Node, 0)}
	var curr *Node

	for len(queue) > 0 {
		curr, queue = queue[0], queue[1:]
		
		for _, c := range curr.Neighbors {
			if _, ok := hm[c]; !ok {
				newNode := &Node{c.Val, make([]*Node, 0)}
				hm[c] = newNode
				queue = append(queue, c)
			}				
		}
	}

	for curr := range hm {
		for _, c := range curr.Neighbors {
			hm[curr].Neighbors = append(hm[curr].Neighbors, hm[c])
		}
	}

	return hm[node]
}
