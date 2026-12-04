/*
start: 2:45pm
idea: map + ll 
t:O(1) s: O(n)
end: 3:40
*/

type Node struct {
	key int
	val int
	next *Node
	prev *Node
}

func NewNode(key, value int) *Node {
	return &Node{
		key: key,
		val: value,
	}
}

type LRUCache struct {
	capacity int
	items map[int]*Node
	head *Node
	tail *Node
}

func Constructor(capacity int) LRUCache {
	var head, tail Node
	head.next = &tail
	tail.prev = &head

    return LRUCache{
		capacity : capacity,
		items : make(map[int]*Node, capacity),
		head : &head,
		tail: &tail,
	}
}

func (this *LRUCache) Get(key int) int { //O(1)
	node, found := this.items[key]
	if !found {
		return -1
	}

	this.removeNode(node)
	this.addToFront(node)
	return node.val
}

func (this *LRUCache) Put(key int, value int) { //O(1)
	if this.capacity == 0 {
		return
	}

    node, found := this.items[key]
	if found {
		node.val = value
		this.removeNode(node) //update LL
		this.addToFront(node)
		return
	}

	if len(this.items) == this.capacity {
		this.evictLRU()
	}

	node = NewNode(key, value)
	this.addToFront(node)
	this.items[key] = node
}

func (this *LRUCache) removeNode(node *Node) { //O(1)
	if node == this.head || node == this.tail {
		return
	}

    node.prev.next = node.next
	node.next.prev = node.prev

	//deleting references for gc
	node.next, node.prev = nil, nil
}

func (this *LRUCache) addToFront(node *Node) { //O(1)
	curFirst := this.head.next

	node.next = curFirst
	node.prev = this.head

	this.head.next = node
	curFirst.prev  = node
}

func (this *LRUCache) evictLRU() { //O(1)
	lastNode := this.tail.prev

	if lastNode == this.head {
		return
	}

	this.removeNode(lastNode)

	delete(this.items, lastNode.key)
}
