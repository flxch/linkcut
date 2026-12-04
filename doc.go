// Package linkcut implements a generic Link-Cut Tree (LinkCutTree) for
// maintaining dynamic forests of comparable elements with amortized O(log n)
// structural edits and O(1) post-expose path aggregations.
//
// Core Operations
//
// A LinkCutTree[T, A] stores isolated nodes via Add (returning true if newly
// inserted), removes them via Remove (returning true if present), connects
// components via Link, detaches a node from its current parent via Cut, and
// re-roots a component via MakeRoot. Queries such as Connected, FindRoot, LCA,
// and Path operate over the represented trees.
//
// Aggregations and Shared Topology
//
// Path aggregation is defined by implementing Aggregator[T, A] with Zero,
// Extract, and Combine methods. New accepts a nil Aggregator: nodes are added
// with the zero aggregate value, while Path returns ErrNilAggregator.
//
// To maintain multiple independent aggregations (such as minimum and maximum)
// over the same underlying tree structure without duplicating edge management
// in caller code, use NewTopology[T], Attach, and View[T, A].
//
// Common Use Cases
//
//   - Dynamic tree connectivity and lowest common ancestor (LCA) queries as
//     parent-child links are added, cut, or re-rooted.
//   - Live path metrics over evolving hierarchies, such as minimum, maximum, or
//     sum of weights along the path from a component root to a node.
//   - Multi-metric monitoring over a shared topology via Topology and View,
//     for example tracking both minimum capacity and maximum latency along
//     active paths simultaneously.
//   - Dynamic tree subproblems in network flow and graph algorithms.
//
// References
//
//   - Sleator, D. D., & Tarjan, R. E. (1983). "A Data Structure for Dynamic
//      Trees."  Journal of Computer and System Sciences, 26(3), 362-391:
//      https://www.cs.cmu.edu/~sleator/papers/dynamic-trees.pdf
//   - Link/cut tree overview: https://en.wikipedia.org/wiki/Link/cut_tree
//   - Link-Cut Tree guide: https://usaco.guide/adv/link-cut-tree

package linkcut
