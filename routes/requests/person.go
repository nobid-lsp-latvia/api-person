// SPDX-License-Identifier: EUPL-1.2

package requests

import "git.zzdats.lv/edim/api-person/routes/objects"

// PersonRequest represents a request data to get patient data from EVK service.
type PersonRequest struct {
	objects.PersonIdentifier
	objects.PersonID
}
