package models

const (
	RoleAdminID      uint64 = 1
	RoleOwnerID      uint64 = 2
	RoleGymManagerID uint64 = 3
	RoleUserID       uint64 = 4
)

var Roles = []Role{
	{ID: RoleAdminID, Name: "Admin"},
	{ID: RoleOwnerID, Name: "Owner"},
	{ID: RoleGymManagerID, Name: "GymManager"},
	{ID: RoleUserID, Name: "User"},
}
