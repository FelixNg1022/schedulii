package models

type Group struct {
	GroupID            int    `json:"groupId" form:"groupId" binding:"required"`
	GroupName          string `json:"groupName" form:"groupName"`
	GroupURL           string `json:"groupUrl" form:"groupUrl"`
	AvailableStartHour int    `json:"availableStartHour" form:"availableStartHour"`
	AvailableEndHour   int    `json:"availableEndHour" form:"availableEndHour"`
}
