# learngo

[English](README.md) | [简体中文](README.zh-CN.md)

Practice code for algorithms, data structures, and design patterns in Go.

## Layout

- `algorithms/sort` — bubble, selection, insertion, shell, quicksort
- `algorithms/search` — binary, interpolation, Fibonacci search
- `datastructures/linkedlist` — singly linked list
- `datastructures/stack` — array stack and linked stack
- `datastructures/tree` — binary tree traversals
- `datastructures/bst` — binary search tree
- `datastructures/avl` — AVL tree
- `patterns/` — one package per pattern:
  abstract factory, adapter, bridge, builder, chain of responsibility,
  command, composite, decorator, facade, factory method, flyweight,
  interpreter, iterator, mediator, memento, observer, prototype, proxy,
  simple factory, singleton, state, strategy, template method
- `examples/channel` — producer / consumer with channels
- `examples/embedding` — struct embedding and a small interface
- `examples/tcp` — line echo server and client

## Test

```bash
go test ./...
go test -race ./...
go vet ./...
```

Requires Go 1.22 or later.
