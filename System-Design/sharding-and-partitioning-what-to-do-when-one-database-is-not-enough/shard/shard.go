// Package shard maps a customer to a database through a fixed number of
// logical shards. The key never changes logical shard; moving data means
// moving whole logical shards between databases and updating the map.
package shard

import (
	"encoding/binary"
	"hash/fnv"
)

const LogicalShards = 1024

// Logical returns the logical shard for a customer id. Never change this
// function once data is written: every key would move.
func Logical(customerID int64) int {
	return int(Hash(customerID) % LogicalShards)
}

// Hash is FNV-1a over the 8 bytes of the id.
func Hash(customerID int64) uint64 {
	h := fnv.New64a()
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(customerID))
	h.Write(b[:])
	return h.Sum64()
}

// Map says which database holds each logical shard. In production it
// lives in a small config table or file that every app instance loads.
type Map struct {
	DBs   []string           // DSNs, index = physical shard
	Owner [LogicalShards]int // logical shard -> index in DBs
}

// Even spreads the logical shards over n databases.
func Even(dbs []string) *Map {
	m := &Map{DBs: dbs}
	for i := range m.Owner {
		m.Owner[i] = i % len(dbs)
	}
	return m
}

// DSN returns the database for a customer.
func (m *Map) DSN(customerID int64) string {
	return m.DBs[m.Owner[Logical(customerID)]]
}

// AddDB adds a database and hands it an equal share of logical shards,
// taking them from the existing databases. It returns the logical shards
// that must be copied to the new database.
func (m *Map) AddDB(dsn string) []int {
	m.DBs = append(m.DBs, dsn)
	newIdx := len(m.DBs) - 1
	want := LogicalShards / len(m.DBs)
	var moved []int
	count := make([]int, len(m.DBs))
	for _, o := range m.Owner {
		count[o]++
	}
	// Take from whoever has the most until the new one has its share.
	for len(moved) < want {
		biggest := 0
		for i, c := range count[:newIdx] {
			if c > count[biggest] {
				biggest = i
			}
		}
		for ls := LogicalShards - 1; ls >= 0; ls-- {
			if m.Owner[ls] == biggest {
				m.Owner[ls] = newIdx
				count[biggest]--
				count[newIdx]++
				moved = append(moved, ls)
				break
			}
		}
	}
	return moved
}
