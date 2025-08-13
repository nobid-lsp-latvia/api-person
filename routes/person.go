// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	"git.zzdats.lv/edim/api-person/routes/objects"
	"git.zzdats.lv/edim/api-person/routes/requests"
	"git.zzdats.lv/edim/api-person/routes/response"

	"azugo.io/azugo"
	"azugo.io/core/http"
	"github.com/valyala/fasthttp"
)

// @operationId patchPerson
// @title Save person data
// @description Method saves person data
// @param SavePersonRequest body requests.SavePersonRequest true "Person identifier"
// @success 200 Person response.Person "Get patient data"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/ [patch].
func (r *router) patchPerson(ctx *azugo.Context) {
	if !ctx.User().HasScope("citizen") {
		ctx.Error(http.ForbiddenError{})

		return
	}

	req := &requests.SavePersonRequest{}
	if err := ctx.Body.JSON(req); err != nil {
		ctx.Error(err)

		return
	}

	userCode := ctx.User().ClaimValue("code")
	if req.PersonCode != "" && userCode != req.PersonCode {
		ctx.Error(http.ForbiddenError{})

		return
	}

	dbReq := requests.DBSavePersonRequest{
		SavePersonRequest: *req,
		RequesterCode:     objects.RequesterCode{RequesterCode: userCode},
	}

	resp := &response.Person{}
	if err := r.Store().Exec(ctx, "person.save_person", dbReq, &resp); err != nil {
		ctx.Error(err)

		return
	}

	ctx.JSON(resp)
}

// @operationId postPerson
// @title Get person data
// @description Method gets person data.
// @param PersonRequest body requests.PersonRequest true "Person identifier"
// @success 200 Person response.Person "Get person data"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/ [post].
func (r *router) getPerson(ctx *azugo.Context) {
	if !ctx.User().HasScope("citizen") {
		ctx.Error(http.ForbiddenError{})

		return
	}

	req := &requests.PersonRequest{}
	if err := ctx.Body.JSON(req); err != nil {
		ctx.Error(err)

		return
	}

	userCode := ctx.User().ClaimValue("code")
	if req.PersonCode != "" && userCode != req.PersonCode {
		ctx.Error(http.ForbiddenError{})

		return
	}

	resp := &response.Person{}
	dbReq := requests.DBGetPersonRequest{
		PersonRequest: *req,
		RequesterCode: objects.RequesterCode{RequesterCode: userCode},
	}

	if err := r.Store().Exec(ctx, "person.get_person", dbReq, &resp); err != nil {
		ctx.Error(err)

		return
	}

	ctx.JSON(resp)
}

// @operationId deletePerson
// @title Delete person data
// @description Method deletes person data.
// @param PersonIdentifier body objects.PersonIdentifier true "Person identifier"
// @success 204 {empty} "No Content"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/ [delete].
func (r *router) deletePerson(ctx *azugo.Context) {
	if !ctx.User().HasScope("citizen") {
		ctx.Error(http.ForbiddenError{})

		return
	}

	req := &objects.PersonIdentifier{}
	if err := ctx.Body.JSON(req); err != nil {
		ctx.Error(err)

		return
	}

	userCode := ctx.User().ClaimValue("code")
	if req.PersonCode != "" && userCode != req.PersonCode {
		ctx.Error(http.ForbiddenError{})

		return
	}

	dbReq := requests.DBGetPersonRequest{
		PersonRequest: requests.PersonRequest{PersonIdentifier: objects.PersonIdentifier{PersonCode: req.PersonCode}},
		RequesterCode: objects.RequesterCode{RequesterCode: userCode},
	}

	err := r.Store().Exec(ctx, "person.delete_person", dbReq, nil)
	if err != nil {
		ctx.Error(err)

		return
	}

	ctx.StatusCode(fasthttp.StatusNoContent)
}
