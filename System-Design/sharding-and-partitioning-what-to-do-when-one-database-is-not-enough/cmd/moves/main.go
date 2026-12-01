// How many customers change database when we go from 3 to 4 databases?
package main

import (
	"fmt"

	"example.com/shards/shard"
)

func main() {
	const customers = 1_000_000

	// Naive: hash(key) % number of databases.
	naive := 0
	for id := int64(1); id <= customers; id++ {
		if shard.Hash(id)%3 != shard.Hash(id)%4 {
			naive++
		}
	}

	// Logical shards with a map.
	m := shard.Even([]string{"db0", "db1", "db2"})
	before := make([]string, customers+1)
	for id := int64(1); id <= customers; id++ {
		before[id] = m.DSN(id)
	}
	movedShards := m.AddDB("db3")
	mapped := 0
	for id := int64(1); id <= customers; id++ {
		if m.DSN(id) != before[id] {
			mapped++
		}
	}

	fmt.Printf("hash %% N, 3 -> 4 databases: %5.1f%% of customers move\n", 100*float64(naive)/customers)
	fmt.Printf("logical shards + map:       %5.1f%% of customers move (%d of %d logical shards)\n",
		100*float64(mapped)/customers, len(movedShards), shard.LogicalShards)
}
