// SPDX-License-Identifier: EUPL-1.2

package requests

import "git.zzdats.lv/edim/api-person/routes/objects"

// DBGetPersonRequest is a request to get a person from the database.
type DBGetPersonRequest struct {
	PersonRequest
	objects.RequesterCode
}
