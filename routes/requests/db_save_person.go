// SPDX-License-Identifier: EUPL-1.2

package requests

import "git.zzdats.lv/edim/api-person/routes/objects"

// DBSavePersonRequest is a request to save a person in the database.
type DBSavePersonRequest struct {
	SavePersonRequest
	objects.RequesterCode
}
