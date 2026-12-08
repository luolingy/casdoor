// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controllers

import (
	"encoding/json"

	"github.com/beego/beego/v2/server/web/pagination"
	"github.com/casdoor/casdoor/object"
	"github.com/casdoor/casdoor/util"
)

// GetAnnouncements
// @Title GetAnnouncements
// @Tag Announcement API
// @Description get announcements, of one owner or of all of them when the owner is empty
// @Param   owner     query    string  false        "The owner of announcements, empty for all of them"
// @Success 200 {array} object.Announcement The Response object
// @router /get-announcements [get]
func (c *ApiController) GetAnnouncements() {
	owner := c.Ctx.Input.Query("owner")

	limit := c.Ctx.Input.Query("pageSize")
	page := c.Ctx.Input.Query("p")
	field := c.Ctx.Input.Query("field")
	value := c.Ctx.Input.Query("value")
	sortField := c.Ctx.Input.Query("sortField")
	sortOrder := c.Ctx.Input.Query("sortOrder")

	if limit == "" || page == "" {
		announcements, err := object.GetAnnouncements(owner)
		if err != nil {
			c.ResponseError(err.Error())
			return
		}
		c.ResponseOk(announcements)
		return
	}

	limitInt := util.ParseInt(limit)
	count, err := object.GetAnnouncementCount(owner, field, value)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	paginator := pagination.SetPaginator(c.Ctx, limitInt, count)
	announcements, err := object.GetPaginationAnnouncements(owner, paginator.Offset(), limitInt, field, value, sortField, sortOrder)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.ResponseOk(announcements, paginator.Nums())
}

// GetAnnouncement
// @Title GetAnnouncement
// @Tag Announcement API
// @Description get announcement
// @Param   id     query    string  true        "The id ( owner/name ) of the announcement"
// @Success 200 {object} object.Announcement The Response object
// @router /get-announcement [get]
func (c *ApiController) GetAnnouncement() {
	id := c.Ctx.Input.Query("id")

	announcement, err := object.GetAnnouncement(id)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.ResponseOk(announcement)
}

// GetActiveAnnouncements
// @Title GetActiveAnnouncements
// @Tag Announcement API
// @Description get the enabled announcements a visitor of the organization is shown: the global ones and the organization's own
// @Param   organization     query    string  false        "The organization of the visitor, empty for the global announcements only"
// @Success 200 {array} object.Announcement The Response object
// @router /get-active-announcements [get]
func (c *ApiController) GetActiveAnnouncements() {
	organization := c.Ctx.Input.Query("organization")

	announcements, err := object.GetActiveAnnouncements(organization)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.ResponseOk(announcements)
}

// UpdateAnnouncement
// @Title UpdateAnnouncement
// @Tag Announcement API
// @Description update announcement
// @Param   id     query    string  true        "The id ( owner/name ) of the announcement"
// @Param   body    body   object.Announcement  true        "The details of the announcement"
// @Success 200 {object} controllers.Response The Response object
// @router /update-announcement [post]
func (c *ApiController) UpdateAnnouncement() {
	id := c.Ctx.Input.Query("id")

	var announcement object.Announcement
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &announcement)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.Data["json"] = WrapActionResponse(object.UpdateAnnouncement(id, &announcement))
	c.ServeJSON()
}

// AddAnnouncement
// @Title AddAnnouncement
// @Tag Announcement API
// @Description add announcement
// @Param   body    body   object.Announcement  true        "The details of the announcement"
// @Success 200 {object} controllers.Response The Response object
// @router /add-announcement [post]
func (c *ApiController) AddAnnouncement() {
	var announcement object.Announcement
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &announcement)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.Data["json"] = WrapActionResponse(object.AddAnnouncement(&announcement))
	c.ServeJSON()
}

// DeleteAnnouncement
// @Title DeleteAnnouncement
// @Tag Announcement API
// @Description delete announcement
// @Param   body    body   object.Announcement  true        "The details of the announcement"
// @Success 200 {object} controllers.Response The Response object
// @router /delete-announcement [post]
func (c *ApiController) DeleteAnnouncement() {
	var announcement object.Announcement
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &announcement)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.Data["json"] = WrapActionResponse(object.DeleteAnnouncement(&announcement))
	c.ServeJSON()
}
