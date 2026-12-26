/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
	hm := make(map[*Node]*Node)
	for curr1 := head; curr1 != nil; curr1 = curr1.Next {
		hm[curr1] =  &Node{curr1.Val, nil, nil}
	}
	for curr1 := head; curr1 != nil; curr1 = curr1.Next {
		dc := hm[curr1]
		dc.Next = hm[curr1.Next]
		dc.Random = hm[curr1.Random]
	}
	return hm[head]
}
