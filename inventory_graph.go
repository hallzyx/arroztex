package main

type GraphStats struct {
	Edges, Repeated, Unresolved, Ambiguous, UnknownSources            int
	MissingRefs, DuplicateRefs, Isolated, Clusters, Cycles, SelfLinks int
}

func inventoryGraph(data []byte) (Inventory, error) {
	b, e := parseInventory(data)
	if e != nil {
		return Inventory{}, e
	}
	index := map[string]int{}
	s := &b.Stats
	for _, n := range b.Nodes {
		switch {
		case n.MissingRef:
			s.MissingRefs++
		case n.DuplicateRef:
			s.DuplicateRefs++
			index[n.ref] = -1
		default:
			index[n.ref] = n.ID
		}
	}
	seen := map[[2]int]bool{}
	for _, d := range b.declarations {
		a := index[d.from]
		if a <= 0 {
			s.UnknownSources++
		}
		for _, ref := range d.targets {
			z := index[ref]
			key := [2]int{a, z}
			switch {
			case a < 0 || z < 0:
				s.Ambiguous++
			case a == 0 || z == 0:
				s.Unresolved++
			case seen[key]:
				s.Repeated++
			default:
				seen[key] = true
				s.Edges++
				from, to := &b.Nodes[a-1], &b.Nodes[z-1]
				from.Outgoing = append(from.Outgoing, z)
				to.Incoming = append(to.Incoming, a)
				if a == z {
					from.Self = true
					s.SelfLinks++
				}
			}
		}
	}
	b.declarations = nil
	b.clusters()
	b.cycles()
	return b, nil
}

// Label weak components independently of edge direction, including singletons.
func (b *Inventory) clusters() {
	for i := range b.Nodes {
		n := &b.Nodes[i]
		if len(n.Incoming)+len(n.Outgoing) == 0 {
			n.Isolated = true
			b.Stats.Isolated++
		}
		if n.Cluster != 0 {
			continue
		}
		b.Stats.Clusters++
		n.Cluster = b.Stats.Clusters
		queue := []int{n.ID}
		for k := 0; k < len(queue); k++ {
			cur := &b.Nodes[queue[k]-1]
			for _, adj := range [][]int{cur.Incoming, cur.Outgoing} {
				for _, id := range adj {
					next := &b.Nodes[id-1]
					if next.Cluster == 0 {
						next.Cluster = n.Cluster
						queue = append(queue, id)
					}
				}
			}
		}
	}
}

// Kosaraju's two passes visit each node and edge once per pass.
// Recursion is bounded by inventoryNodes. Count cyclic groups, not paths.
func (b *Inventory) cycles() {
	visited := make([]bool, len(b.Nodes)+1)
	var order []int
	var walk func(int, bool, *[]int)
	walk = func(id int, reverse bool, ids *[]int) {
		if visited[id] {
			return
		}
		visited[id] = true
		n := &b.Nodes[id-1]
		adj := n.Outgoing
		if reverse {
			adj = n.Incoming
		}
		for _, next := range adj {
			walk(next, reverse, ids)
		}
		*ids = append(*ids, id)
	}
	for _, n := range b.Nodes {
		walk(n.ID, false, &order)
	}
	clear(visited)
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		if visited[id] {
			continue
		}
		var group []int
		walk(id, true, &group)
		if len(group) > 1 || b.Nodes[id-1].Self {
			b.Stats.Cycles++
			for _, v := range group {
				b.Nodes[v-1].Cycle = b.Stats.Cycles
			}
		}
	}
}
