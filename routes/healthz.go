// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	"git.zzdats.lv/edim/api-person/routes/response"

	"azugo.io/azugo"
	"github.com/valyala/fasthttp"
	"go.uber.org/zap"
)

func (r *router) healthz(ctx *azugo.Context) {
	ctx.SkipRequestLog()

	if err := r.App.Store().Ping(ctx); err != nil {
		ctx.Log().Error("database health check failed", zap.Error(err))
		ctx.StatusCode(fasthttp.StatusFailedDependency)
		ctx.JSON(&response.HealthzResponse{
			Status:      response.HealthzFail,
			Description: ctx.App().AppName,
		})

		return
	}

	ctx.JSON(&response.HealthzResponse{
		Status:      response.HealthzPass,
		Description: ctx.App().AppName,
	})
}
