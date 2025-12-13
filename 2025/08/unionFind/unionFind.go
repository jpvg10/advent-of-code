package unionFind

type unionFind struct {
	parent, size []int
	components   int
}

func New(n int) *unionFind {
	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}
	return &unionFind{parent: parent, size: size, components: n}
}

func (uf *unionFind) Find(p int) int {
	for p != uf.parent[p] {
		uf.parent[p] = uf.parent[uf.parent[p]]
		p = uf.parent[p]
	}
	return p
}

func (uf *unionFind) Union(p, q int) {
	rootP := uf.Find(p)
	rootQ := uf.Find(q)
	if rootP != rootQ {
		if uf.size[rootP] < uf.size[rootQ] {
			uf.parent[rootP] = rootQ
			uf.size[rootQ] += uf.size[rootP]
			uf.size[rootP] = 0
		} else {
			uf.parent[rootQ] = rootP
			uf.size[rootP] += uf.size[rootQ]
			uf.size[rootQ] = 0
		}
		uf.components--
	}
}

func (uf *unionFind) Sizes() []int {
	return uf.size
}

func (uf *unionFind) Components() int {
	return uf.components
}
