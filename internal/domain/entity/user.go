package entity

import "github.com/ducthangng/geofleet/ride-service/service/helper"

type UserRole int

const (
	USER_ROLE_UNSPECIFIED UserRole = iota + 1
	USER_ROLE_PASSENGER
	USER_ROLE_DRIVER
)

func (u UserRole) String() string {
	switch u {
	case USER_ROLE_PASSENGER:
		return "USER_ROLE_PASSENGER"
	case USER_ROLE_DRIVER:
		return "USER_ROLE_DRIVER"
	default:
		return "USER_ROLE_UNSPECIFIED"
	}
}

type UserStatus int

const (
	USER_STATUS_WAITING UserStatus = iota + 1
	USER_STATUS_WITH_RIDE
	USER_STATUS_DROPPING_OFF
)

func (u UserStatus) String() string {
	switch u {
	case USER_STATUS_WAITING:
		return "USER_STATUS_WAITING"
	case USER_STATUS_WITH_RIDE:
		return "USER_STATUS_WITH_RIDE"
	case USER_STATUS_DROPPING_OFF:
		return "USER_STATUS_DROPPING_OFF"
	default:
		return "USER_STATUS_WAITING"
	}
}

var userStatusMapping = map[string]UserStatus{
	"USER_STATUS_WAITING":      USER_STATUS_WAITING,
	"USER_STATUS_WITH_RIDE":    USER_STATUS_WITH_RIDE,
	"USER_STATUS_DROPPING_OFF": USER_STATUS_DROPPING_OFF,
}

func ConvertToUserStatus(s string) UserStatus {
	data, ok := userStatusMapping[s]
	if !ok {
		return USER_STATUS_WAITING
	}

	return data
}

type User struct {
	ID          string
	Fullname    string
	Username    string
	Password    string
	Address     string
	Phone       string
	DateCreated string
}

func (u *User) Verify() bool {
	if len(u.Fullname) < 8 || len(u.Username) < 8 || len(u.Phone) != 10 || len(u.Address) < 10 {
		return false
	}

	// check if Fullname or Username contain special characters.
	fullNameChecker := helper.ContainsSpecialStrict(u.Fullname)
	if !fullNameChecker {
		return fullNameChecker
	}

	usernameChecker := helper.ContainsSpecialStrict(u.Username)
	if !usernameChecker {
		return usernameChecker
	}

	return true
}
