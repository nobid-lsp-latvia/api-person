// SPDX-License-Identifier: EUPL-1.2

package requests

import "git.zzdats.lv/edim/api-person/routes/objects"

// SavePersonRequest represents the request to save a person.
type SavePersonRequest struct {
	objects.PersonData
}
