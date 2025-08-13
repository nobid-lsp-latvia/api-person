// SPDX-License-Identifier: EUPL-1.2

package objects

// PersonContact represents person contact information.
type PersonContact struct {
	// ContactType is the type of contact information (e.g. `email`, `phone`).
	ContactType string `json:"type" example:"email"`
	// Value is the contact information value.
	Value string `json:"value" example:"example@email.com"`
}
