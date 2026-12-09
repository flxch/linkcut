package linkcut_test

import (
    "fmt"
    "github.com/flxch/linkcut"
)


type sumInts struct{}
func (sumInts) Zero() int            { return 0 }
func (sumInts) Extract(v int) int    { return v }
func (sumInts) Combine(a, b int) int { return a + b }

func ExampleLinkCutTree() {
    tree := linkcut.New[int, int](sumInts{})

    tree.Add(10)
    tree.Add(20)
    tree.Add(30)

    // Link 20 under 10, then 30 under 20: 10 -> 20 -> 30
    if err := tree.Link(20, 10); err != nil {
        panic(err)
    }
    if err := tree.Link(30, 20); err != nil {
        panic(err)
    }

    sum, err := tree.Path(30)
    if err != nil {
        panic(err)
    }
    fmt.Println("Path sum to 30:", sum)

    // Cut edge between 30 and its parent (20)
    if err := tree.Cut(30); err != nil {
        panic(err)
    }
    sum, err = tree.Path(30)
    if err != nil {
        panic(err)
    }

    fmt.Println("Path sum to 30 after cut:", sum)

    // Output:
    // Path sum to 30: 60
    // Path sum to 30 after cut: 30
}


type Node struct {
    ID     int
    Weight int
}

type MinWeight struct{}
func (MinWeight) Zero() int            { return 0 }
func (MinWeight) Extract(n Node) int   { return n.Weight }
func (MinWeight) Combine(a, b int) int { return min(a, b) }

type MaxWeight struct{}
func (MaxWeight) Zero() int            { return 0 }
func (MaxWeight) Extract(n Node) int   { return n.Weight }
func (MaxWeight) Combine(a, b int) int { return max(a, b) }

func ExampleTopology() {
    top := linkcut.NewTopology[Node]()
    minView, err := linkcut.Attach(top, MinWeight{})
    if err != nil {
        panic(err)
    }
    maxView, err := linkcut.Attach(top, MaxWeight{})
    if err != nil {
        panic(err)
    }

    // Add nodes.
    a := Node{ID: 1, Weight: 40}
    top.Add(a)
    b := Node{ID: 2, Weight: 10}
    top.Add(b)
    c := Node{ID: 3, Weight: 75}
    top.Add(c)
    d := Node{ID: 4, Weight: 25}
    top.Add(d)

    // Build chain: a (40) -> b (10) -> c (75) -> d (25)
    if err := top.Link(b, a); err != nil {
        panic(err)
    }
    if err := top.Link(c, b); err != nil {
        panic(err)
    }
    if err := top.Link(d, c); err != nil {
        panic(err)
    }

    pathMin, err := minView.Path(d)
    if err != nil {
        panic(err)
    }
    pathMax, err := maxView.Path(d)
    if err != nil {
        panic(err)
    }
    fmt.Printf("Path a..d -> min: %d, max: %d\n", pathMin, pathMax)

    // Cut edge b -> c, then check path to c and remove d
    if err := top.Cut(c); err != nil {
        panic(err)
    }
    if ok := top.Remove(d); !ok {
        panic("node does not exist")
    }

    pathMin, err = minView.Path(c)
    if err != nil {
        panic(err)
    }
    pathMax, err = maxView.Path(c)
    if err != nil {
        panic(err)
    }
    fmt.Printf("Path to c after cut & remove -> min: %d, max: %d, len: %d\n", pathMin, pathMax, top.Len())

    // Output:
    // Path a..d -> min: 10, max: 75
    // Path to c after cut & remove -> min: 75, max: 75, len: 3
}
