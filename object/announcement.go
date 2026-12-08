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

package object

import (
	"fmt"

	"github.com/casdoor/casdoor/util"
	"github.com/xorm-io/core"
)

// AnnouncementGlobalOwner is the owner of a global announcement: one that every organization shows.
// It is the sentinel Casdoor already uses for the records and settings that belong to no organization,
// so a global announcement is written by a global admin only, and an organization's own announcement
// by that organization's admin.
const AnnouncementGlobalOwner = "admin"

type Announcement struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Name        string `xorm:"varchar(100) notnull pk" json:"name"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`
	UpdatedTime string `xorm:"varchar(100)" json:"updatedTime"`

	DisplayName string `xorm:"varchar(200)" json:"displayName"`
	Content     string `xorm:"mediumtext" json:"content"`
	Enabled     bool   `json:"enabled"`
}

// GetAnnouncements returns the announcements of an owner, or all of them when the owner is empty
func GetAnnouncements(owner string) ([]*Announcement, error) {
	announcements := []*Announcement{}
	session := ormer.Engine.Desc("created_time")
	if owner != "" {
		session = session.And("owner = ?", owner)
	}
	err := session.Find(&announcements)
	if err != nil {
		return nil, err
	}

	return announcements, nil
}

// GetActiveAnnouncements returns what a visitor of the organization is shown: the enabled global
// announcements and the enabled ones of the organization itself, newest first. An empty organization
// yields the global ones only, which is what a sign-in page that knows no organization yet shows.
func GetActiveAnnouncements(organization string) ([]*Announcement, error) {
	announcements := []*Announcement{}
	session := ormer.Engine.Desc("created_time").Where("enabled = ?", true)
	if organization == "" {
		session = session.And("owner = ?", AnnouncementGlobalOwner)
	} else {
		session = session.In("owner", []string{AnnouncementGlobalOwner, organization})
	}
	err := session.Find(&announcements)
	if err != nil {
		return nil, err
	}

	return announcements, nil
}

func getAnnouncement(owner string, name string) (*Announcement, error) {
	announcement := Announcement{Owner: owner, Name: name}
	existed, err := ormer.Engine.Get(&announcement)
	if err != nil {
		return nil, err
	}

	if existed {
		return &announcement, nil
	}
	return nil, nil
}

func GetAnnouncement(id string) (*Announcement, error) {
	owner, name := util.GetOwnerAndNameFromIdNoCheck(id)
	return getAnnouncement(owner, name)
}

func UpdateAnnouncement(id string, announcement *Announcement) (bool, error) {
	owner, name := util.GetOwnerAndNameFromIdNoCheck(id)
	if a, err := getAnnouncement(owner, name); err != nil {
		return false, err
	} else if a == nil {
		return false, nil
	}

	announcement.UpdatedTime = util.GetCurrentTime()

	_, err := ormer.Engine.ID(core.PK{owner, name}).AllCols().Update(announcement)
	if err != nil {
		return false, err
	}

	return true, nil
}

func AddAnnouncement(announcement *Announcement) (bool, error) {
	if announcement.CreatedTime == "" {
		announcement.CreatedTime = util.GetCurrentTime()
	}

	affected, err := ormer.Engine.Insert(announcement)
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

func DeleteAnnouncement(announcement *Announcement) (bool, error) {
	affected, err := ormer.Engine.ID(core.PK{announcement.Owner, announcement.Name}).Delete(&Announcement{})
	if err != nil {
		return false, err
	}

	return affected != 0, nil
}

func (announcement *Announcement) GetId() string {
	return fmt.Sprintf("%s/%s", announcement.Owner, announcement.Name)
}

func GetAnnouncementCount(owner, field, value string) (int64, error) {
	session := GetSession(owner, -1, -1, field, value, "", "")
	return session.Count(&Announcement{})
}

func GetPaginationAnnouncements(owner string, offset, limit int, field, value, sortField, sortOrder string) ([]*Announcement, error) {
	announcements := []*Announcement{}
	session := GetSession(owner, offset, limit, field, value, sortField, sortOrder)
	err := session.Find(&announcements)
	if err != nil {
		return announcements, err
	}

	return announcements, nil
}
