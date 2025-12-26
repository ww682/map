package main

import (
	"fmt"
	"hash/fnv"
)

type entry struct {
	key   string
	value interface{}
	next  *entry
}

type Map struct {
	buckets  []*entry
	size     int //已存储的元素个数
	capacity int //桶的个数
}

//创建一个Map
func New(capacity int) *Map {
	if capacity <= 0 {
		capacity = 16
	}
	return &Map{
		buckets:  make([]*entry, capacity),
		capacity: capacity,
	}
}

// 获取key的hash值
func (m *Map) hash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32()) % m.capacity
}
func (m *Map) Set(key string, value interface{}) {
	index := m.hash(key)
	bucket := m.buckets[index]
	for bucket != nil {
		if bucket.key == key {
			bucket.value = value
			return
		}
		bucket = bucket.next
	}
	entry := &entry{
		key:   key,
		value: value,
		next:  m.buckets[index],
	}
	m.buckets[index] = entry
	m.size++
}
func (m *Map) Get(key string) (interface{}, bool) {
	index := m.hash(key)
	bucket := m.buckets[index]
	for bucket != nil {
		if bucket.key == key {
			return bucket.value, true
		}
		bucket = bucket.next
	}
	return nil, false
}
func (m *Map) Delete(key string) bool {
	index := m.hash(key)
	prev := m.buckets[index]
	if prev != nil && prev.key == key {
		m.buckets[index] = prev.next
		m.size--
		return true
	}
	for prev != nil && prev.next != nil {
		if prev.next.key == key {
			prev.next = prev.next.next
			m.size--
			return true
		}
		prev = prev.next
	}
	return false
}

func (m *Map) Size() int {
	return m.size
}

func main() {
	m := New(16)
	m.Set("name", "张三")
	m.Set("age", 20)

	name, _ := m.Get("name")
	fmt.Println("name:", name)

	age, _ := m.Get("age")
	fmt.Println("age:", age)

	m.Delete("age")
	_, err := m.Get("age")
	fmt.Println("删除后获取age:", err)
}
