/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
	dummyHead := &Node{}
	var prev *Node
	prev = dummyHead
	curr1 := head
	var curr2 *Node
	hm := make(map[*Node]*Node)
	for curr1 != nil {
		curr2 = &Node{curr1.Val, nil, nil}
		hm[curr1] = curr2
		prev.Next = curr2
		prev = curr2
		curr2 = curr2.Next
		curr1 = curr1.Next
	}
	curr1 = head
	curr2 = dummyHead.Next
	for curr1 != nil {
		curr2.Next = hm[curr1.Next]
		curr2.Random = hm[curr1.Random]
		curr1 = curr1.Next
		curr2 = curr2.Next
	}
	return dummyHead.Next
}
