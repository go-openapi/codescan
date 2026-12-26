// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package response_generic_body exercises response wrappers declared in a separate file.
package response_generic_body

type Response[T any] struct {
	// in: body
	Body struct {
		Payload T `json:"payload"`
	}

	RequestID string
}

type Envelope[T any] struct {
	Body T
}
