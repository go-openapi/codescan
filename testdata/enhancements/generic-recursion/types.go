// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package generic_recursion has a field of a recursive generic type.
package generic_recursion

// Order is a type argument.
//
// swagger:model
type Order struct {
	ID string `json:"id"`
}

// Node is generic and recursive.
type Node[T any] struct {
	Value    T         `json:"value"`
	Next     *Node[T]  `json:"next,omitempty"`
	Children []Node[T] `json:"children,omitempty"`
}

// Recursive has a field of a recursive generic type.
//
// swagger:model
type Recursive struct {
	Node Node[Order] `json:"node"`
}
