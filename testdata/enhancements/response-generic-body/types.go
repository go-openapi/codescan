// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package response_generic_body

// swagger:model
type Order struct {
	ID string `json:"id"`
}

// swagger:response OrderResponse
type OrderResponse Response[Order]

// swagger:response OrderEnvelope
type OrderEnvelope Envelope[Order]
