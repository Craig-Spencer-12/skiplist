/*
Interesting Bits:

Spent a little time understanding the role of the interface here a little better.
The idea is that we want a generic List that we can search, insert and print
and the implenation of a skip list is just one way to do that. I had quite a bit of
trouble figuring out how to have the interface be self referential and I had to resort
to generics, which doesn't feel super clean but whatever. I also tried having the
insert function simply modify the List but in Go you can't modify the reciever like that.
Something like `func (n **node) insert(n int)` is not allowed.

You were right about the search function being wrong initially.
The test case just wasn't complex enough to catch it.

With the insert function I ditched the idea of calculating the coin flips ahead of time.
Things were getting complicated with keeping track of that data through the recursive
stack and watching for the maximum number of coin flips. Instead I used the dummy nodes.
Insert makes sure there is always a dummy node pointing to nil. This gives room for a new
maximum coin flip and then exits once that max is reached. And having one extra layer
of dummy->nil is basically zero cost.

In the recursive insert function we return the previouisly inserted node so that we can
link down to it in the next layer up, assuming the coin flip succeeds. Once the coin flip
fails the previously inserted node will be nil which causes all recursive calls to return

Cleaned up the print function by noticing we can reuse the concept of the
dummy node to tell if we are at the start of a line

Not 100% sure everything works in all edge cases but adding and searching for 1000s
of elements worked cleanly
*/

package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

type List[T any] interface {
	Search(n int) bool
	Insert(n int) T
	Print()
}

type SkipList struct {
	value int
	next  *SkipList
	down  *SkipList
}

func NewSkipList() *SkipList {
	return &SkipList{
		value: math.MinInt64,
	}
}

/*
Looks for integer in the skip list returning
whether the element was found or not.
*/
func (sl *SkipList) Search(n int) bool {

	if sl.value == n {
		return true
	}

	if sl.next != nil && sl.next.value <= n {
		return sl.next.Search(n)
	} else if sl.down != nil {
		return sl.down.Search(n)
	}

	return false
}

/*
Adds an element to the skip list, ignoring repeated elements.
Adds a layer to the skip list if required, then calls recursive function.
*/
func (sl *SkipList) Insert(n int) *SkipList {
	head := sl
	if sl.next != nil {
		head = NewSkipList()
		head.down = sl
	}

	head.insertRecursive(n)
	return head
}

func (sl *SkipList) insertRecursive(n int) *SkipList {
	if sl == nil || sl.value == n {
		return nil
	}

	var prevNode *SkipList
	if sl.next != nil && sl.next.value <= n {
		return sl.next.insertRecursive(n)
	} else if sl.down != nil {
		prevNode = sl.down.insertRecursive(n)
	}

	if sl.down == nil || (prevNode != nil && rand.IntN(2) == 0) {
		temp := sl.next
		sl.next = &SkipList{
			value: n,
			next:  temp,
			down:  prevNode,
		}

		return sl.next
	}

	return nil
}

/*
Prints the full Skip List to stdout
*/
func (sl *SkipList) Print() {
	if sl == nil {
		return
	}

	if sl.value == math.MinInt64 {
		fmt.Print("$ -> ")
		sl.next.Print()
		fmt.Println("")
		sl.down.Print()
		return
	}

	fmt.Print(sl.value, " -> ")
	sl.next.Print()
}

func main() {
	sl := NewSkipList()
	for i := 0; i < 20; i++ { // Teak number of inserted elements here
		sl = sl.Insert(rand.IntN(1000))
		// sl = sl.Insert(i)
	}

	// for i := 0; i < 100; i++ {
	// 	fmt.Println(i, " ", sl.Search(i))
	// }

	sl.Print()
}
