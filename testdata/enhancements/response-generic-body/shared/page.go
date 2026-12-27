// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package shared declares a generic response wrapper imported by another package.
package shared

// Page wraps one page of results.
type Page[T any] struct {
	// The page content.
	//
	// in: body
	Body struct {
		Items []T `json:"items"`
		Next  *T  `json:"next,omitempty"`
	}

	// Total number of results.
	//
	// minimum: 0
	Total int64 `json:"X-Total"`
}
