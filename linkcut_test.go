package linkcut_test

import (
    "errors"
    "testing"

    "github.com/flxch/linkcut"
)


func TestLinkCutTree_NilAggregator(t *testing.T) {
    tree := linkcut.New[int, int](nil)
    if tree == nil {
        t.Fatal("expected non-nil LinkCutTree when agg is nil")
    }

    if !tree.Add(1) || !tree.Add(2) || !tree.Add(3) {
        t.Fatal("expected Add to succeed for distinct nodes when agg is nil")
    }
    if tree.Add(2) {
        t.Fatal("expected duplicate Add(2) to return false")
    }
    if tree.Len() != 3 {
        t.Fatalf("expected Len() == 3, got %d", tree.Len())
    }

    if err := tree.Link(2, 1); err != nil {
        t.Fatalf("Link(2, 1) failed: %v", err)
    }
    if err := tree.Link(3, 2); err != nil {
        t.Fatalf("Link(3, 2) failed: %v", err)
    }

    if !tree.Connected(1, 3) {
        t.Fatal("expected 1 and 3 to be connected")
    }
    if lca, ok := tree.LCA(1, 3); !ok || lca != 1 {
        t.Fatalf("expected LCA(1, 3) == 1, got %d (ok=%v)", lca, ok)
    }

    got, err := tree.Path(3)
    if !errors.Is(err, linkcut.ErrNilAggregator) {
        t.Fatalf("expected ErrNilAggregator from Path(3), got %v", err)
    }
    if got != 0 {
        t.Fatalf("expected zero value 0 on ErrNilAggregator, got %d", got)
    }

    if err := tree.MakeRoot(3); err != nil {
        t.Fatalf("MakeRoot(3) failed: %v", err)
    }
    if root, ok := tree.FindRoot(1); !ok || root != 3 {
        t.Fatalf("expected FindRoot(1) == 3 after MakeRoot(3), got %d (ok=%v)", root, ok)
    }

    if err := tree.Cut(2); err != nil {
        t.Fatalf("Cut(2) failed: %v", err)
    }
    if tree.Connected(2, 3) {
        t.Fatal("expected 2 and 3 to be disconnected after Cut(2)")
    }

    if !tree.Remove(3) {
        t.Fatal("expected Remove(3) to return true")
    }
    if tree.Has(3) || tree.Len() != 2 {
        t.Fatalf("expected 3 to be removed and Len() == 2, has=%v len=%d", tree.Has(3), tree.Len())
    }
}


type item struct {
    id  int
    val int
}

type minAgg struct{}

func (minAgg) Zero() int          { return 0 }
func (minAgg) Extract(x item) int { return x.val }
func (minAgg) Combine(a, b int) int {
    if a < b {
        return a
    }
    return b
}

type maxAgg struct{}

func (maxAgg) Zero() int          { return 0 }
func (maxAgg) Extract(x item) int { return x.val }
func (maxAgg) Combine(a, b int) int {
    if a > b {
        return a
    }
    return b
}

type sumAgg struct{}

func (sumAgg) Zero() int          { return 0 }
func (sumAgg) Extract(x item) int { return x.val }
func (sumAgg) Combine(a, b int) int { return a + b }


func TestAddHasLenAndDuplicate(t *testing.T) {
    tree := linkcut.New[item, int](sumAgg{})

    a := item{id: 1, val: 10}
    b := item{id: 2, val: 20}

    if tree.Len() != 0 {
        t.Fatalf("expected len 0, got %d", tree.Len())
    }
    if tree.Has(a) {
        t.Fatal("expected Has(a) to be false before Add")
    }

    if !tree.Add(a) {
        t.Fatalf("Add(a) failed")
    }
    if tree.Add(a) {
        t.Fatalf("Add(a) did not fail")
    }
    if !tree.Add(b) {
        t.Fatalf("Add(b) failed")
    }

    if !tree.Has(a) || !tree.Has(b) {
        t.Fatal("expected both a and b to exist")
    }
    if tree.Len() != 2 {
        t.Fatalf("expected len 2, got %d", tree.Len())
    }
}

func TestLinkCutMakeRootConnectedAndLCA(t *testing.T) {
    tree := linkcut.New[item, int](sumAgg{})

    n1 := item{id: 1, val: 1}
    n2 := item{id: 2, val: 2}
    n3 := item{id: 3, val: 3}
    n4 := item{id: 4, val: 4}
    missing := item{id: 99, val: 99}

    for _, n := range []item{n1, n2, n3, n4} {
        if !tree.Add(n) {
            t.Fatalf("Add(%v) failed", n)
        }
    }

    // Build tree:
    //   n1
    //  /  \
    // n2  n3
    //      |
    //      n4
    if err := tree.Link(n2, n1); err != nil {
        t.Fatalf("Link(n2, n1) failed: %v", err)
    }
    if err := tree.Link(n3, n1); err != nil {
        t.Fatalf("Link(n3, n1) failed: %v", err)
    }
    if err := tree.Link(n4, n3); err != nil {
        t.Fatalf("Link(n4, n3) failed: %v", err)
    }

    // Cycle / same-tree check
    if err := tree.Link(n1, n4); !errors.Is(err, linkcut.ErrSameTree) {
        t.Fatalf("expected ErrSameTree when linking across same tree, got %v", err)
    }
    if err := tree.Link(missing, n1); !errors.Is(err, linkcut.ErrInvalidNode) {
        t.Fatalf("expected ErrInvalidNode for missing node, got %v", err)
    }

    if !tree.Connected(n2, n4) {
        t.Fatal("expected n2 and n4 to be connected")
    }
    if tree.Connected(n2, missing) {
        t.Fatal("expected disconnected/missing node to return false")
    }

    lca, ok := tree.LCA(n2, n4)
    if !ok || lca != n1 {
        t.Fatalf("expected LCA(n2, n4) = n1, got %v (ok=%v)", lca, ok)
    }

    // Re-root at n4 and check LCA between n2 and n1
    if err := tree.MakeRoot(n4); err != nil {
        t.Fatalf("MakeRoot(n4) failed: %v", err)
    }
    root, ok := tree.FindRoot(n2)
    if !ok || root != n4 {
        t.Fatalf("expected FindRoot(n2) = n4 after MakeRoot(n4), got %v (ok=%v)", root, ok)
    }

    // Cutting root should fail with ErrRootNoParent
    if err := tree.Cut(n4); !errors.Is(err, linkcut.ErrRootNoParent) {
        t.Fatalf("expected ErrRootNoParent when cutting root n4, got %v", err)
    }

    // Cut edge between n3 and its parent (n4)
    if err := tree.Cut(n3); err != nil {
        t.Fatalf("Cut(n3) failed: %v", err)
    }
    if tree.Connected(n3, n4) {
        t.Fatal("expected n3 and n4 to be disconnected after Cut(n3)")
    }
    if !tree.Connected(n3, n2) {
        t.Fatal("expected n3 and n2 to remain connected along the n3-n1-n2 branch")
    }
}

func TestPathQueriesAndRemove(t *testing.T) {
    tree := linkcut.New[item, int](sumAgg{})

    a := item{id: 1, val: 5}
    b := item{id: 2, val: 15}
    c := item{id: 3, val: 25}

    for _, n := range []item{a, b, c} {
        if !tree.Add(n) {
            t.Fatalf("Add failed")
        }
    }
    if err := tree.Link(b, a); err != nil {
        t.Fatalf("Link(b, a) failed: %v", err)
    }
    if err := tree.Link(c, b); err != nil {
        t.Fatalf("Link(c, b) failed: %v", err)
    }

    got, err := tree.Path(c)
    if err != nil {
        t.Fatalf("Path(c) failed: %v", err)
    }
    if got != 45 {
        t.Fatalf("expected path sum 45, got %d", got)
    }

    if !tree.Remove(b) {
        t.Fatalf("Remove(b) failed")
    }
    if tree.Has(b) || tree.Len() != 2 {
        t.Fatalf("expected b removed and len 2, has=%v len=%d", tree.Has(b), tree.Len())
    }
    if tree.Remove(b) {
        t.Fatalf("Renmove(b) did not fail")
    }
}

func TestTopologyMultipleViewsAndBackfill(t *testing.T) {
    top := linkcut.NewTopology[item]()

    n1 := item{id: 1, val: 30}
    n2 := item{id: 2, val: 5}
    n3 := item{id: 3, val: 60}
    n4 := item{id: 4, val: 12}

    if !top.Add(n1) {
        t.Fatalf("Add(n1) failed")
    }

    // Attach minView after n1 already exists; backfill should include n1.
    minView, err := linkcut.Attach(top, minAgg{})
    if err != nil {
        t.Fatalf("Attach(minAgg) failed: %v", err)
    }
    maxView, err := linkcut.Attach(top, maxAgg{})
    if err != nil {
        t.Fatalf("Attach(maxAgg) failed: %v", err)
    }

    for _, n := range []item{n2, n3, n4} {
        if !top.Add(n) {
            t.Fatalf("Add(%v) failed", n)
        }
    }

    // Chain: n1 (30) -> n2 (5) -> n3 (60) -> n4 (12)
    if err := top.Link(n2, n1); err != nil {
        t.Fatalf("Link(n2, n1) failed: %v", err)
    }
    if err := top.Link(n3, n2); err != nil {
        t.Fatalf("Link(n3, n2) failed: %v", err)
    }
    if err := top.Link(n4, n3); err != nil {
        t.Fatalf("Link(n4, n3) failed: %v", err)
    }

    pMin, err := minView.Path(n4)
    if err != nil || pMin != 5 {
        t.Fatalf("expected min path 5, got %d (err=%v)", pMin, err)
    }
    pMax, err := maxView.Path(n4)
    if err != nil || pMax != 60 {
        t.Fatalf("expected max path 60, got %d (err=%v)", pMax, err)
    }

    // Cut before n3 and remove n4, then query path to n3.
    if err := top.Cut(n3); err != nil {
        t.Fatalf("Cut(n3) failed: %v", err)
    }
    if !top.Remove(n4){
        t.Fatalf("Remove(n4) failed")
    }

    pMinAfter, err := minView.Path(n3)
    if err != nil || pMinAfter != 60 {
        t.Fatalf("expected min path 60 after cut & remove, got %d (err=%v)", pMinAfter, err)
    }
    pMaxAfter, err := maxView.Path(n3)
    if err != nil || pMaxAfter != 60 {
        t.Fatalf("expected max path 60 after cut & remove, got %d (err=%v)", pMaxAfter, err)
    }
    if top.Len() != 3 {
        t.Fatalf("expected topology len 3, got %d", top.Len())
    }
}
