# learngo

[English](README.md) | [简体中文](README.zh-CN.md)

用 Go 练习算法、数据结构和设计模式。

## 目录

- `algorithms/sort` — 冒泡、选择、插入、希尔、快速排序
- `algorithms/search` — 二分、插值、斐波那契查找
- `datastructures/linkedlist` — 单向链表
- `datastructures/stack` — 顺序栈和链式栈
- `datastructures/tree` — 二叉树遍历
- `datastructures/bst` — 二叉搜索树
- `datastructures/avl` — AVL 树
- `patterns/` — 每个模式一个包：
  抽象工厂、适配器、桥接、建造者、职责链、命令、组合、装饰、外观、
  工厂方法、享元、解释器、迭代器、中介者、备忘录、观察者、原型、代理、
  简单工厂、单例、状态、策略、模板方法
- `examples/channel` — 用 channel 做生产者 / 消费者
- `examples/embedding` — 结构体嵌套和一个小接口
- `examples/tcp` — 按行回显的 TCP 服务端和客户端

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
```

需要 Go 1.22 或更高版本。
