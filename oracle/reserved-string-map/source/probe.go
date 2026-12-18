package mapprobe

func Observe(keys []string, key, val string) int {
	m := make(map[string]int, len(keys))
	for i, k := range keys {
		m[k] = i + 1
	}
	got := m[key]
	alias := m
	alias[val] = 17
	got = got*23 + m[key]
	delete(alias, key)
	got = got*31 + len(m)
	clear(m)
	return got*7 + len(alias)
}
