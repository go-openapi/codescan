// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package alias_strfmt

import "time"

// Node is recursive.
type Node struct {
	Value Code  `json:"value"`
	Next  *Node `json:"next"`
}

// NodeAlias is an alias of a recursive struct.
//
// swagger:model
type NodeAlias = Node

// Stamp has no annotation.
type Stamp = time.Time

// StampChain goes through Stamp to time.Time.
//
// swagger:model
type StampChain = Stamp

// Table is an alias of a map.
//
// swagger:model
type Table = map[string]Code

// Nodes is an alias of a list of structs.
//
// swagger:model
type Nodes = []Node

// Tables is an alias of a list of maps.
//
// swagger:model
type Tables = []map[string]Code

// Anything is an alias of a list without a type.
//
// swagger:model
type Anything = []any

// ShapeParams uses the shapes that a query parameter cannot have, and StampChain.
//
// swagger:parameters shapes
type ShapeParams struct {
	// in: query
	Stamp StampChain `json:"stamp"`
	// in: query
	Table Table `json:"table"`
	// in: query
	Nodes Nodes `json:"nodes"`
	// in: query
	Tables Tables `json:"tables"`
	// in: query
	Anything Anything `json:"anything"`
}

// swagger:route GET /shapes shapes
//
// Responses:
//
//	200: list
func Shapes() {}
