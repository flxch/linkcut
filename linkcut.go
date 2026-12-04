package linkcut

import "errors"

var (
    ErrInvalidNode   = errors.New("linkcut: unknown node")
    ErrSameTree      = errors.New("linkcut: nodes are already in the same tree")
    ErrRootNoParent  = errors.New("linkcut: node is a root and has no parent")
    ErrNilInterface  = errors.New("linkcut: nil interface implementation")
    ErrNilAggregator = errors.New("linkcut: nil aggregator")
)

// Aggregator lifts node values of type T into aggregate type A and combines
// values associatively along a path.
type Aggregator[T any, A any] interface {
    Zero() A
    Extract(val T) A
    Combine(a, b A) A
}

type node[T comparable, A any] struct {
    val    T
    agg    A
    size   int
    left   *node[T, A]
    right  *node[T, A]
    parent *node[T, A]
    rev    bool
}

type syncer[T comparable] interface {
    addNode(val T) bool
    removeNode(val T) bool
    linkNodes(child, parent T) error
    cutNode(u T) error
    makeRootNode(u T) error
}

// LinkCutTree maintains a dynamic collection of trees keyed by comparable values
// of type T, supporting O(log n) structural edits and O(1) post-expose path aggregates.
type LinkCutTree[T comparable, A any] struct {
    nodes map[T]*node[T, A]
    agg   Aggregator[T, A]
}

// New creates a LinkCutTree using agg for path aggregation. A nil agg is
// permitted; Add will initialize nodes with the zero value of A, and Path will
// return ErrNilAggregator.
func New[T comparable, A any](agg Aggregator[T, A]) *LinkCutTree[T, A] {
    return &LinkCutTree[T, A]{
        nodes: make(map[T]*node[T, A]),
        agg:   agg,
    }
}

// Add inserts a new isolated node with val into the tree collection and reports
// whether it was newly added.
func (t *LinkCutTree[T, A]) Add(val T) bool {
    return t.addNode(val)
}

func (t *LinkCutTree[T, A]) addNode(val T) bool {
    if _, exists := t.nodes[val]; exists {
        return false
    }
    var agg A
    if t.agg != nil {
        agg = t.agg.Extract(val)
    }
    t.nodes[val] = &node[T, A]{
        val:  val,
        agg:  agg,
        size: 1,
    }
    return true
}

// Has reports whether val exists in the tree collection.
func (t *LinkCutTree[T, A]) Has(val T) bool {
    _, exists := t.nodes[val]
    return exists
}

// Remove detaches val from its tree and deletes it from the collection,
// reporting whether val existed.
func (t *LinkCutTree[T, A]) Remove(val T) bool {
    return t.removeNode(val)
}

func (t *LinkCutTree[T, A]) removeNode(val T) bool {
    n, exists := t.nodes[val]
    if !exists {
        return false
    }

    t.expose(n)
    t.push(n)

    if n.left != nil {
        n.left.parent = nil
        n.left = nil
    }
    if n.right != nil {
        n.right.parent = nil
        n.right = nil
    }
    n.parent = nil
    n.rev = false
    t.pull(n)

    delete(t.nodes, val)
    return true
}

// Len returns the number of nodes currently in the tree collection.
func (t *LinkCutTree[T, A]) Len() int {
    return len(t.nodes)
}

// Connected reports whether u and v belong to the same represented tree.
func (t *LinkCutTree[T, A]) Connected(u, v T) bool {
    nu, okU := t.nodes[u]
    nv, okV := t.nodes[v]
    if !okU || !okV {
        return false
    }
    if nu == nv {
        return true
    }
    return t.findRootNode(nu) == t.findRootNode(nv)
}

// FindRoot returns the root element of the represented tree containing u.
func (t *LinkCutTree[T, A]) FindRoot(u T) (T, bool) {
    nu, exists := t.nodes[u]
    if !exists {
        var zero T
        return zero, false
    }
    return t.findRootNode(nu).val, true
}

// MakeRoot re-roots the represented tree containing u so that u becomes the root.
func (t *LinkCutTree[T, A]) MakeRoot(u T) error {
    return t.makeRootNode(u)
}

func (t *LinkCutTree[T, A]) makeRootNode(u T) error {
    nu, exists := t.nodes[u]
    if !exists {
        return ErrInvalidNode
    }
    t.expose(nu)
    nu.rev = !nu.rev
    t.push(nu)
    return nil
}

// Link attaches child as a child of parent in the represented trees.
func (t *LinkCutTree[T, A]) Link(child, parent T) error {
    return t.linkNodes(child, parent)
}

func (t *LinkCutTree[T, A]) linkNodes(child, parent T) error {
    nc, okC := t.nodes[child]
    np, okP := t.nodes[parent]
    if !okC || !okP {
        return ErrInvalidNode
    }
    if err := t.makeRootNode(child); err != nil {
        return err
    }
    t.expose(np)
    if t.findRootNode(np) == nc {
        return ErrSameTree
    }
    if err := t.makeRootNode(child); err != nil {
        return err
    }
    t.expose(np)
    nc.parent = np
    t.expose(nc)
    return nil
}

// Cut removes the edge between u and its current parent in the represented tree.
func (t *LinkCutTree[T, A]) Cut(u T) error {
    return t.cutNode(u)
}

func (t *LinkCutTree[T, A]) cutNode(u T) error {
    nu, exists := t.nodes[u]
    if !exists {
        return ErrInvalidNode
    }
    t.expose(nu)
    t.push(nu)
    if nu.left == nil {
        return ErrRootNoParent
    }
    leftChild := nu.left
    nu.left = nil
    leftChild.parent = nil
    t.pull(nu)
    return nil
}

// LCA returns the lowest common ancestor of u and v when both share the same tree.
func (t *LinkCutTree[T, A]) LCA(u, v T) (T, bool) {
    nu, okU := t.nodes[u]
    nv, okV := t.nodes[v]
    if !okU || !okV {
        var zero T
        return zero, false
    }
    if nu == nv {
        t.expose(nu)
        return u, true
    }
    t.expose(nu)
    lca := t.expose(nv)
    if t.findRootNode(nu) != t.findRootNode(nv) {
        var zero T
        return zero, false
    }
    return lca.val, true
}

// Path exposes v and returns the aggregate over all nodes on the path from the
// root of v's represented tree to v.
func (t *LinkCutTree[T, A]) Path(v T) (A, error) {
    var zero A
    if t.agg == nil {
        return zero, ErrNilAggregator
    }
    nv, exists := t.nodes[v]
    if !exists {
        return t.agg.Zero(), ErrInvalidNode
    }
    t.expose(nv)
    t.push(nv)
    t.pull(nv)
    return nv.agg, nil
}

func (t *LinkCutTree[T, A]) pull(x *node[T, A]) {
    if x == nil {
        return
    }
    t.push(x.left)
    t.push(x.right)
    size := 1
    if x.left != nil {
        size += x.left.size
    }
    if x.right != nil {
        size += x.right.size
    }
    x.size = size

    if t.agg == nil {
        var zero A
        x.agg = zero
        return
    }
    agg := t.agg.Extract(x.val)
    if x.left != nil {
        agg = t.agg.Combine(x.left.agg, agg)
    }
    if x.right != nil {
        agg = t.agg.Combine(agg, x.right.agg)
    }
    x.agg = agg
}

func (t *LinkCutTree[T, A]) push(x *node[T, A]) {
    if x == nil || !x.rev {
        return
    }
    x.left, x.right = x.right, x.left
    if x.left != nil {
        x.left.rev = !x.left.rev
    }
    if x.right != nil {
        x.right.rev = !x.right.rev
    }
    x.rev = false
}

func (t *LinkCutTree[T, A]) findRootNode(u *node[T, A]) *node[T, A] {
    t.expose(u)
    curr := u
    t.push(curr)
    for curr.left != nil {
        curr = curr.left
        t.push(curr)
    }
    t.splay(curr)
    return curr
}

func (t *LinkCutTree[T, A]) expose(u *node[T, A]) *node[T, A] {
    var last *node[T, A]
    for curr := u; curr != nil; curr = curr.parent {
        t.splay(curr)
        if curr == u {
            curr.right = nil
        } else {
            curr.right = last
        }
        if last != nil {
            last.parent = curr
        }
        t.pull(curr)
        last = curr
    }
    t.splay(u)
    return last
}

func (t *LinkCutTree[T, A]) splay(x *node[T, A]) {
    if x == nil {
        return
    }

    var stack []*node[T, A]
    for curr := x; ; curr = curr.parent {
        t.push(curr.parent)
        t.push(curr)
        stack = append(stack, curr)
        if isAuxRoot(curr) {
            break
        }
    }
    for i := len(stack) - 1; i >= 0; i-- {
        t.push(stack[i])
    }

    for !isAuxRoot(x) {
        p := x.parent
        if isAuxRoot(p) {
            t.rotate(x)
        } else {
            g := p.parent
            if (x == p.left) == (p == g.left) {
                t.rotate(p)
                t.rotate(x)
            } else {
                t.rotate(x)
                t.rotate(x)
            }
        }
    }
}

func (t *LinkCutTree[T, A]) rotate(x *node[T, A]) {
    p := x.parent
    if p == nil {
        return
    }
    g := p.parent
    wasAuxRoot := isAuxRoot(p)

    t.push(g)
    t.push(p)
    t.push(x)

    if x == p.left {
        b := x.right
        x.right = p
        p.left = b
        if b != nil {
            b.parent = p
        }
    } else if x == p.right {
        b := x.left
        x.left = p
        p.right = b
        if b != nil {
            b.parent = p
        }
    } else {
        return
    }

    x.parent = g
    if !wasAuxRoot && g != nil {
        if p == g.left {
            g.left = x
        } else if p == g.right {
            g.right = x
        }
    }
    p.parent = x

    t.pull(p)
    t.pull(x)
}

func isAuxRoot[T comparable, A any](x *node[T, A]) bool {
    if x == nil || x.parent == nil {
        return true
    }
    return x.parent.left != x && x.parent.right != x
}

// View exposes path queries for a single Aggregator synchronized with a Topology.
type View[T comparable, A any] struct {
    tree *LinkCutTree[T, A]
}

// Path returns the aggregate over the path from the root of v's tree to v.
func (v *View[T, A]) Path(node T) (A, error) {
    return v.tree.Path(node)
}

// Connected reports whether u and v share a tree in this view.
func (v *View[T, A]) Connected(u, vNode T) bool {
    return v.tree.Connected(u, vNode)
}

// Topology shares structural tree membership and edits across attached Views.
type Topology[T comparable] struct {
    nodes map[T]struct{}
    views []syncer[T]
}

// NewTopology creates a shared dynamic tree topology keyed by T.
func NewTopology[T comparable]() *Topology[T] {
    return &Topology[T]{
        nodes: make(map[T]struct{}),
    }
}

// Attach registers a new aggregation view with the topology and backfills
// any existing nodes.
func Attach[T comparable, A any](top *Topology[T], agg Aggregator[T, A]) (*View[T, A], error) {
    if top == nil {
        return nil, ErrNilInterface
    }
    lct := New[T, A](agg)
    for val := range top.nodes {
        if !lct.addNode(val) {
            return nil, ErrInvalidNode
        }
    }
    top.views = append(top.views, lct)
    return &View[T, A]{tree: lct}, nil
}

// Add inserts val into the topology and all attached views, reporting whether
// val was newly inserted.
func (top *Topology[T]) Add(val T) bool {
    if _, exists := top.nodes[val]; exists {
        return false
    }
    for i, v := range top.views {
        if !v.addNode(val) {
            for j := i - 1; j >= 0; j-- {
                _ = top.views[j].removeNode(val)
            }
            return false
        }
    }
    top.nodes[val] = struct{}{}
    return true
}

// Remove detaches and deletes val from all attached views and the topology,
// reporting whether val existed.
func (top *Topology[T]) Remove(val T) bool {
    if _, exists := top.nodes[val]; !exists {
        return false
    }
    for _, v := range top.views {
        _ = v.removeNode(val)
    }
    delete(top.nodes, val)
    return true
}

// Link attaches child under parent across all attached views.
func (top *Topology[T]) Link(child, parent T) error {
    for i, v := range top.views {
        if err := v.linkNodes(child, parent); err != nil {
            for j := i - 1; j >= 0; j-- {
                _ = top.views[j].cutNode(child)
            }
            return err
        }
    }
    return nil
}

// Cut removes the edge between u and its parent across all attached views.
func (top *Topology[T]) Cut(u T) error {
    for _, v := range top.views {
        if err := v.cutNode(u); err != nil {
            return err
        }
    }
    return nil
}

// MakeRoot re-roots the tree containing u across all attached views.
func (top *Topology[T]) MakeRoot(u T) error {
    for _, v := range top.views {
        if err := v.makeRootNode(u); err != nil {
            return err
        }
    }
    return nil
}

// Len returns the number of nodes in the shared topology.
func (top *Topology[T]) Len() int {
    return len(top.nodes)
}

/*
package linkcut

import "errors"

var (
    ErrInvalidNode  = errors.New("linkcut: unknown node")
    ErrDuplicateID  = errors.New("linkcut: duplicate node")
    ErrSameTree     = errors.New("linkcut: nodes are already in the same tree")
    ErrRootNoParent = errors.New("linkcut: node is a root and has no parent")
    ErrNilInterface = errors.New("linkcut: nil interface implementation")
)

// Aggregator lifts node values of type T into aggregate type A and combines
// values associatively along a path.
type Aggregator[T any, A any] interface {
    Zero() A
    Extract(val T) A
    Combine(a, b A) A
}

type node[T comparable, A any] struct {
    val    T
    agg    A
    size   int
    left   *node[T, A]
    right  *node[T, A]
    parent *node[T, A]
    rev    bool
}

type syncer[T comparable] interface {
    addNode(val T) error
    removeNode(val T) error
    linkNodes(child, parent T) error
    cutNode(u T) error
    makeRootNode(u T) error
}

// LinkCutTree maintains a dynamic collection of trees keyed by comparable values
// of type T, supporting O(log n) structural edits and O(1) post-expose path aggregates.
type LinkCutTree[T comparable, A any] struct {
    nodes map[T]*node[T, A]
    agg   Aggregator[T, A]
}

// New creates a LinkCutTree using agg for path aggregation.
func New[T comparable, A any](agg Aggregator[T, A]) (*LinkCutTree[T, A], error) {
    if agg == nil {
        return nil, ErrNilInterface
    }
    return &LinkCutTree[T, A]{
        nodes: make(map[T]*node[T, A]),
        agg:   agg,
    }, nil
}

// Add inserts a new isolated node with val into the tree collection.
func (t *LinkCutTree[T, A]) Add(val T) error {
    return t.addNode(val)
}

func (t *LinkCutTree[T, A]) addNode(val T) error {
    if _, exists := t.nodes[val]; exists {
        return ErrDuplicateID
    }
    t.nodes[val] = &node[T, A]{
        val:  val,
        agg:  t.agg.Extract(val),
        size: 1,
    }
    return nil
}

// Has reports whether val exists in the tree collection.
func (t *LinkCutTree[T, A]) Has(val T) bool {
    _, exists := t.nodes[val]
    return exists
}

// Remove detaches val from its tree and deletes it from the collection.
func (t *LinkCutTree[T, A]) Remove(val T) error {
    return t.removeNode(val)
}

func (t *LinkCutTree[T, A]) removeNode(val T) error {
    n, exists := t.nodes[val]
    if !exists {
        return ErrInvalidNode
    }

    t.expose(n)
    t.push(n)

    if n.left != nil {
        n.left.parent = nil
        n.left = nil
    }
    if n.right != nil {
        n.right.parent = nil
        n.right = nil
    }
    n.parent = nil
    n.rev = false
    t.pull(n)

    delete(t.nodes, val)
    return nil
}

// Len returns the number of nodes currently in the tree collection.
func (t *LinkCutTree[T, A]) Len() int {
    return len(t.nodes)
}

// Connected reports whether u and v belong to the same represented tree.
func (t *LinkCutTree[T, A]) Connected(u, v T) bool {
    nu, okU := t.nodes[u]
    nv, okV := t.nodes[v]
    if !okU || !okV {
        return false
    }
    if nu == nv {
        return true
    }
    return t.findRootNode(nu) == t.findRootNode(nv)
}

// FindRoot returns the root element of the represented tree containing u.
func (t *LinkCutTree[T, A]) FindRoot(u T) (T, bool) {
    nu, exists := t.nodes[u]
    if !exists {
        var zero T
        return zero, false
    }
    return t.findRootNode(nu).val, true
}

// MakeRoot re-roots the represented tree containing u so that u becomes the root.
func (t *LinkCutTree[T, A]) MakeRoot(u T) error {
    return t.makeRootNode(u)
}

func (t *LinkCutTree[T, A]) makeRootNode(u T) error {
    nu, exists := t.nodes[u]
    if !exists {
        return ErrInvalidNode
    }
    t.expose(nu)
    nu.rev = !nu.rev
    t.push(nu)
    return nil
}

// Link attaches child as a child of parent in the represented trees.
func (t *LinkCutTree[T, A]) Link(child, parent T) error {
    return t.linkNodes(child, parent)
}

func (t *LinkCutTree[T, A]) linkNodes(child, parent T) error {
    nc, okC := t.nodes[child]
    np, okP := t.nodes[parent]
    if !okC || !okP {
        return ErrInvalidNode
    }
    if err := t.makeRootNode(child); err != nil {
        return err
    }
    t.expose(np)
    if t.findRootNode(np) == nc {
        return ErrSameTree
    }
    if err := t.makeRootNode(child); err != nil {
        return err
    }
    t.expose(np)
    nc.parent = np
    t.expose(nc)
    return nil
}

// Cut removes the edge between u and its current parent in the represented tree.
func (t *LinkCutTree[T, A]) Cut(u T) error {
    return t.cutNode(u)
}

func (t *LinkCutTree[T, A]) cutNode(u T) error {
    nu, exists := t.nodes[u]
    if !exists {
        return ErrInvalidNode
    }
    t.expose(nu)
    t.push(nu)
    if nu.left == nil {
        return ErrRootNoParent
    }
    leftChild := nu.left
    nu.left = nil
    leftChild.parent = nil
    t.pull(nu)
    return nil
}

// LCA returns the lowest common ancestor of u and v when both share the same tree.
func (t *LinkCutTree[T, A]) LCA(u, v T) (T, bool) {
    nu, okU := t.nodes[u]
    nv, okV := t.nodes[v]
    if !okU || !okV {
        var zero T
        return zero, false
    }
    if nu == nv {
        t.expose(nu)
        return u, true
    }
    t.expose(nu)
    lca := t.expose(nv)
    if t.findRootNode(nu) != t.findRootNode(nv) {
        var zero T
        return zero, false
    }
    return lca.val, true
}

// Path exposes v and returns the aggregate over all nodes on the path from the
// root of v's represented tree to v.
func (t *LinkCutTree[T, A]) Path(v T) (A, error) {
    nv, exists := t.nodes[v]
    if !exists {
        return t.agg.Zero(), ErrInvalidNode
    }
    t.expose(nv)
    t.push(nv)
    t.pull(nv)
    return nv.agg, nil
}

func (t *LinkCutTree[T, A]) pull(x *node[T, A]) {
    if x == nil {
        return
    }
    t.push(x.left)
    t.push(x.right)
    agg := t.agg.Extract(x.val)
    size := 1
    if x.left != nil {
        agg = t.agg.Combine(x.left.agg, agg)
        size += x.left.size
    }
    if x.right != nil {
        agg = t.agg.Combine(agg, x.right.agg)
        size += x.right.size
    }
    x.agg = agg
    x.size = size
}

func (t *LinkCutTree[T, A]) push(x *node[T, A]) {
    if x == nil || !x.rev {
        return
    }
    x.left, x.right = x.right, x.left
    if x.left != nil {
        x.left.rev = !x.left.rev
    }
    if x.right != nil {
        x.right.rev = !x.right.rev
    }
    x.rev = false
}

func (t *LinkCutTree[T, A]) findRootNode(u *node[T, A]) *node[T, A] {
    t.expose(u)
    curr := u
    t.push(curr)
    for curr.left != nil {
        curr = curr.left
        t.push(curr)
    }
    t.splay(curr)
    return curr
}

func (t *LinkCutTree[T, A]) expose(u *node[T, A]) *node[T, A] {
    var last *node[T, A]
    for curr := u; curr != nil; curr = curr.parent {
        t.splay(curr)
        if curr == u {
            curr.right = nil
        } else {
            curr.right = last
        }
        if last != nil {
            last.parent = curr
        }
        t.pull(curr)
        last = curr
    }
    t.splay(u)
    return last
}

func (t *LinkCutTree[T, A]) splay(x *node[T, A]) {
    if x == nil {
        return
    }

    var stack []*node[T, A]
    for curr := x; ; curr = curr.parent {
        t.push(curr.parent)
        t.push(curr)
        stack = append(stack, curr)
        if isAuxRoot(curr) {
            break
        }
    }
    for i := len(stack) - 1; i >= 0; i-- {
        t.push(stack[i])
    }

    for !isAuxRoot(x) {
        p := x.parent
        if isAuxRoot(p) {
            t.rotate(x)
        } else {
            g := p.parent
            if (x == p.left) == (p == g.left) {
                t.rotate(p)
                t.rotate(x)
            } else {
                t.rotate(x)
                t.rotate(x)
            }
        }
    }
}

func (t *LinkCutTree[T, A]) rotate(x *node[T, A]) {
    p := x.parent
    if p == nil {
        return
    }
    g := p.parent
    wasAuxRoot := isAuxRoot(p)

    t.push(g)
    t.push(p)
    t.push(x)

    if x == p.left {
        b := x.right
        x.right = p
        p.left = b
        if b != nil {
            b.parent = p
        }
    } else if x == p.right {
        b := x.left
        x.left = p
        p.right = b
        if b != nil {
            b.parent = p
        }
    } else {
        return
    }

    x.parent = g
    if !wasAuxRoot && g != nil {
        if p == g.left {
            g.left = x
        } else if p == g.right {
            g.right = x
        }
    }
    p.parent = x

    t.pull(p)
    t.pull(x)
}

func isAuxRoot[T comparable, A any](x *node[T, A]) bool {
    if x == nil || x.parent == nil {
        return true
    }
    return x.parent.left != x && x.parent.right != x
}

// View exposes path queries for a single Aggregator synchronized with a Topology.
type View[T comparable, A any] struct {
    tree *LinkCutTree[T, A]
}

// Path returns the aggregate over the path from the root of v's tree to v.
func (v *View[T, A]) Path(node T) (A, error) {
    return v.tree.Path(node)
}

// Connected reports whether u and v share a tree in this view.
func (v *View[T, A]) Connected(u, vNode T) bool {
    return v.tree.Connected(u, vNode)
}

// Topology shares structural tree membership and edits across attached Views.
type Topology[T comparable] struct {
    nodes map[T]struct{}
    views []syncer[T]
}

// NewTopology creates a shared dynamic tree topology keyed by T.
func NewTopology[T comparable]() *Topology[T] {
    return &Topology[T]{
        nodes: make(map[T]struct{}),
    }
}

// Attach registers a new aggregation view with the topology and backfills
// any existing nodes.
func Attach[T comparable, A any](top *Topology[T], agg Aggregator[T, A]) (*View[T, A], error) {
    if top == nil {
        return nil, ErrNilInterface
    }
    lct, err := New[T, A](agg)
    if err != nil {
        return nil, err
    }
    for val := range top.nodes {
        if err := lct.addNode(val); err != nil {
            return nil, err
        }
    }
    top.views = append(top.views, lct)
    return &View[T, A]{tree: lct}, nil
}

// Add inserts val into the topology and all attached views.
func (top *Topology[T]) Add(val T) error {
    if _, exists := top.nodes[val]; exists {
        return ErrDuplicateID
    }
    for i, v := range top.views {
        if err := v.addNode(val); err != nil {
            for j := i - 1; j >= 0; j-- {
                _ = top.views[j].removeNode(val)
            }
            return err
        }
    }
    top.nodes[val] = struct{}{}
    return nil
}

// Remove detaches and deletes val from all attached views and the topology.
func (top *Topology[T]) Remove(val T) error {
    if _, exists := top.nodes[val]; !exists {
        return ErrInvalidNode
    }
    for _, v := range top.views {
        if err := v.removeNode(val); err != nil {
            return err
        }
    }
    delete(top.nodes, val)
    return nil
}

// Link attaches child under parent across all attached views.
func (top *Topology[T]) Link(child, parent T) error {
    for i, v := range top.views {
        if err := v.linkNodes(child, parent); err != nil {
            for j := i - 1; j >= 0; j-- {
                _ = top.views[j].cutNode(child)
            }
            return err
        }
    }
    return nil
}

// Cut removes the edge between u and its parent across all attached views.
func (top *Topology[T]) Cut(u T) error {
    for _, v := range top.views {
        if err := v.cutNode(u); err != nil {
            return err
        }
    }
    return nil
}

// MakeRoot re-roots the tree containing u across all attached views.
func (top *Topology[T]) MakeRoot(u T) error {
    for _, v := range top.views {
        if err := v.makeRootNode(u); err != nil {
            return err
        }
    }
    return nil
}

// Len returns the number of nodes in the shared topology.
func (top *Topology[T]) Len() int {
    return len(top.nodes)
}
*/
