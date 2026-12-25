package main

type ticket struct {
	priority uint32
	label [2]byte
}

func gather(empty bool) uint32 {
	var candidates []ticket
	for i := 0; i < 3; i++ {
		if !empty && i != 1 {
			candidates = append(candidates, ticket{priority: uint32(1+i), label: [2]byte{byte(i), 1}})
		}
	}
	println("before", candidates == nil, len(candidates))
	order := func(items []ticket) {
		for a := 0; a < len(items); a++ {
			for b := a+1; b < len(items); b++ {
				if items[b].priority > items[a].priority {
					items[a], items[b] = items[b], items[a]
				}
			}
		}
		if len(items) > 0 {
			items[0].priority += 10
		}
	}
	order(candidates)
	if len(candidates) > 0 {
		println("first", candidates[0].priority, candidates[0].label[0])
	}
	order(candidates)
	println("after", candidates == nil, len(candidates))
	var total uint32
	for _, item := range candidates {
		println("item", item.priority, item.label[0], item.label[1])
		total += item.priority
	}
	return total
}
