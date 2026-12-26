// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package user

import (
	"net/http"
	"slices"

	user_model "gitea.dev/models/user"
	"gitea.dev/modules/optional"
	"gitea.dev/modules/setting"
	api "gitea.dev/modules/structs"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/convert"
	"gitea.dev/services/gitdiff"
	user_service "gitea.dev/services/user"
	"gitea.dev/services/webtheme"
)

// GetUserSettings returns user settings
func GetUserSettings(ctx *context.APIContext) {
	// swagger:operation GET /user/settings user getUserSettings
	// ---
	// summary: Get user settings
	// produces:
	// - application/json
	// responses:
	//   "200":
	//     "$ref": "#/responses/UserSettings"
	ctx.JSON(http.StatusOK, convert.User2UserSettings(ctx.Doer))
}

// UpdateUserSettings returns user settings
func UpdateUserSettings(ctx *context.APIContext) {
	// swagger:operation PATCH /user/settings user updateUserSettings
	// ---
	// summary: Update user settings
	// parameters:
	// - name: body
	//   in: body
	//   schema:
	//     "$ref": "#/definitions/UserSettingsOptions"
	// produces:
	// - application/json
	// responses:
	//   "200":
	//     "$ref": "#/responses/UserSettings"
	//   default:
	//     "$ref": "#/responses/error"

	form := web.GetForm[*api.UserSettingsOptions](ctx)

	if form.EmailNotificationsPreference != nil && *form.EmailNotificationsPreference != ctx.Doer.EmailNotificationsPreference && !setting.Service.EnableNotifyMail {
		ctx.APIError(http.StatusForbidden, "email notifications are disabled")
		return
	}

	if form.FullName != nil && *form.FullName != ctx.Doer.FullName && user_model.IsFeatureDisabledWithLoginType(ctx.Doer, setting.UserFeatureChangeFullName) {
		ctx.APIError(http.StatusForbidden, "changing full name is disabled")
		return
	}

	// empty means default, and an unchanged value passes so that clients can send back what they read
	isNewValue := func(val *string, current string) bool { return val != nil && *val != "" && *val != current }
	switch {
	case isNewValue(form.Language, ctx.Doer.Language) && !slices.Contains(setting.Langs, *form.Language):
		ctx.APIError(http.StatusUnprocessableEntity, "unknown language")
		return
	case isNewValue(form.Theme, ctx.Doer.Theme) && webtheme.GetThemeMetaInfo(*form.Theme) == nil:
		ctx.APIError(http.StatusUnprocessableEntity, "unknown theme")
		return
	case isNewValue(form.DiffViewStyle, ctx.Doer.DiffViewStyle) && *form.DiffViewStyle != gitdiff.DiffStyleUnified && *form.DiffViewStyle != gitdiff.DiffStyleSplit:
		ctx.APIError(http.StatusUnprocessableEntity, "unknown diff view style")
		return
	}

	opts := &user_service.UpdateOptions{
		FullName:            optional.FromPtr(form.FullName),
		Description:         optional.FromPtr(form.Description),
		Website:             optional.FromPtr(form.Website),
		Location:            optional.FromPtr(form.Location),
		Language:            optional.FromPtr(form.Language),
		Theme:               optional.FromPtr(form.Theme),
		DiffViewStyle:       optional.FromPtr(form.DiffViewStyle),
		KeepEmailPrivate:    optional.FromPtr(form.HideEmail),
		KeepActivityPrivate: optional.FromPtr(form.HideActivity),

		EmailNotificationsPreference: optional.FromPtr(form.EmailNotificationsPreference),
	}
	if err := user_service.UpdateUser(ctx, ctx.Doer, opts); err != nil {
		ctx.APIErrorInternal(err)
		return
	}

	ctx.JSON(http.StatusOK, convert.User2UserSettings(ctx.Doer))
}
