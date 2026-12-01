package shard

import "testing"

func TestAddDBMovesOnlyItsShare(t *testing.T) {
	m := Even([]string{"db0", "db1", "db2"})
	before := map[int64]string{}
	for id := int64(1); id <= 100000; id++ {
		before[id] = m.DSN(id)
	}
	moved := m.AddDB("db3")
	if len(moved) != LogicalShards/4 {
		t.Fatalf("moved %d logical shards", len(moved))
	}
	changed := 0
	for id, dsn := range before {
		if now := m.DSN(id); now != dsn {
			if now != "db3" {
				t.Fatalf("customer %d moved %s -> %s, only moves to db3 are allowed", id, dsn, now)
			}
			changed++
		}
	}
	t.Logf("customers moved: %.1f%%", 100*float64(changed)/float64(len(before)))
}
