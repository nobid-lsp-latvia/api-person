// SPDX-License-Identifier: EUPL-1.2

package objects

// PersonData represents the data of a person.
type PersonData struct {
	PersonIdentifier
	PersonID
	// GivenName is the first name of the person.
	GivenName string `json:"givenName" example:"John"`
	// FamilyName is the last name of the person.
	FamilyName string `json:"familyName" example:"Doe"`
	// PersonContact represents list of contact information.
	PersonContact *[]PersonContact `json:"contacts"`
}
