package main

type packet struct {
	priority uint32
	label [2]byte
}

func gatherPair(leftOn, rightOn, extra, trim bool) uint32 {
	var (
		left []packet
		right []packet
	)
	for slot := 0; slot < 2; slot++ {
		if leftOn {
			left = append(left, packet{priority: uint32(slot+1), label: [2]byte{byte(slot), 1}})
		}
		if rightOn {
			right = append(right, packet{priority: uint32(slot+3), label: [2]byte{byte(slot), 2}})
		}
	}
	println("before", left == nil, len(left), right == nil, len(right))
	order := func(items []packet) {
		if len(items) == 2 && items[1].priority > items[0].priority {
			items[0], items[1] = items[1], items[0]
		}
		if len(items) > 0 {
			items[0].priority += 10
		}
	}
	order(left)
	order(right)
	if len(left) > 0 {
		println("left-sorted", left[0].priority, left[0].label[0])
	}
	if len(right) > 0 {
		println("right-sorted", right[0].priority, right[0].label[0])
	}
	if extra {
		left = append(left, packet{priority: 9, label: [2]byte{9, 1}})
	}
	if trim {
		right = right[:min(1, len(right))]
	}
	println("after", left == nil, len(left), right == nil, len(right))
	var total uint32
	for _, item := range left {
		println("left", item.priority, item.label[0], item.label[1])
		total += item.priority
	}
	for _, item := range right {
		println("right", item.priority, item.label[0], item.label[1])
		total += item.priority
	}
	return total
}
