# Two Sum in a BST

> Striver SDE Sheet 142 · Day 21 BST II — inorder flattens the BST to a sorted array, where converging pointers answer the pair question. Go, stdlib only, tested.

## Problem

Do two *distinct* nodes of a BST sum to a target? (A value equal to half the target must appear twice to count — using one node twice is the classic wrong answer, pinned by a test.)

## Approach

A BST's inorder is a sorted array, and "pair summing to target in a sorted array" is the two-pointer walk: too small moves the left pointer, too large the right, converging in linear time. Flatten, then point — two known tools composed, no new algorithm. The O(h)-space refinement replaces the flattened array with two lazy iterators (a forward and a backward BST iterator, built from #143's machinery) so the pointers walk the tree directly; worth naming in an interview, rarely worth the extra code.

**Complexity:** O(n) time, O(n) space (O(h) with dual iterators).

## Visual walkthrough

Read the picture top to bottom — each numbered frame is one moment of the algorithm
running on this repo's test example.

![Step-by-step visual walkthrough](viz.svg)

## Run

    go test ./...   # verify
    go run .        # demo

---

One of 191 repos solving Striver's SDE Sheet in Go — stdlib only, one problem per repo, every solution tested. Browse the set: [`dsa-*` repos](https://github.com/Sreenivas-Sadhu-Prabhakara?tab=repositories&q=dsa-&type=source).
