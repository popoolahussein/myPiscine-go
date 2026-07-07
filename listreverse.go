package piscine

func ListReverse(l *List) {
	if l == nil || l.Head == nil || l.Head.Next == nil {
		return
	}

	var prev *NodeL = nil
	current := l.Head
	next := current.Next

	for current != nil {
		next = current.Next
		current.Next = prev
		prev = current
		current = next
	}

	l.Tail = l.Head
	l.Head = prev
}
