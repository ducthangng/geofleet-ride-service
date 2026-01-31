package entity

import "strings"

type RideStatus int

const (
	RIDE_STATUS_UNSPECIFIED RideStatus = iota
	RIDE_STATUS_CREATED
	RIDE_STATUS_MATCHING
	RIDE_STATUS_ACCEPTED
	// arrived at pickup point
	RIDE_STATUS_ARRIVED
	RIDE_STATUS_IN_PROGRESS
	RIDE_STATUS_COMPLETED
	RIDE_STATUS_CANCELLED
)

func (r RideStatus) String() string {
	switch r {
	case RIDE_STATUS_UNSPECIFIED:
		return "RIDE_STATUS_UNSPECIFIED"
	case RIDE_STATUS_CREATED:
		return "RIDE_STATUS_CREATED"
	case RIDE_STATUS_MATCHING:
		return "RIDE_STATUS_MATCHING"
	case RIDE_STATUS_ACCEPTED:
		return "RIDE_STATUS_ACCEPTED"
	case RIDE_STATUS_ARRIVED:
		return "RIDE_STATUS_ARRIVED"
	case RIDE_STATUS_IN_PROGRESS:
		return "RIDE_STATUS_IN_PROGRESS"
	case RIDE_STATUS_COMPLETED:
		return "RIDE_STATUS_COMPLETED"
	case RIDE_STATUS_CANCELLED:
		return "RIDE_STATUS_CANCELLED"

	default:
		return ""
	}
}

var rideStatusMapShorten = map[string]RideStatus{
	"UNSPECIFIED": RIDE_STATUS_UNSPECIFIED,
	"CREATED":     RIDE_STATUS_CREATED,
	"MATCHING":    RIDE_STATUS_MATCHING,
	"ACCEPTED":    RIDE_STATUS_ACCEPTED,
	"ARRIVED":     RIDE_STATUS_ARRIVED,
	"IN_PROGRESS": RIDE_STATUS_IN_PROGRESS,
	"COMPLETED":   RIDE_STATUS_COMPLETED,
	"CANCELLED":   RIDE_STATUS_CANCELLED,
}

func (r RideStatus) DBString() string {
	switch r {
	case RIDE_STATUS_UNSPECIFIED:
		return "UNSPECIFIED"
	case RIDE_STATUS_CREATED:
		return "CREATED"
	case RIDE_STATUS_MATCHING:
		return "MATCHING"
	case RIDE_STATUS_ACCEPTED:
		return "ACCEPTED"
	case RIDE_STATUS_ARRIVED:
		return "ARRIVED"
	case RIDE_STATUS_IN_PROGRESS:
		return "IN_PROGRESS"
	case RIDE_STATUS_COMPLETED:
		return "COMPLETED"
	case RIDE_STATUS_CANCELLED:
		return "CANCELLED"

	default:
		return ""
	}
}

func (r RideStatus) IsValidRideStatus() bool {
	if r == RIDE_STATUS_UNSPECIFIED ||
		r == RIDE_STATUS_CREATED ||
		r == RIDE_STATUS_MATCHING ||
		r == RIDE_STATUS_ACCEPTED ||
		r == RIDE_STATUS_ARRIVED ||
		r == RIDE_STATUS_IN_PROGRESS ||
		r == RIDE_STATUS_COMPLETED ||
		r == RIDE_STATUS_CANCELLED {
		return true
	}

	return false
}

// Tạo một map để mapping ngược từ string sang enum
var rideStatusMap = map[string]RideStatus{
	"RIDE_STATUS_UNSPECIFIED": RIDE_STATUS_UNSPECIFIED,
	"RIDE_STATUS_CREATED":     RIDE_STATUS_CREATED,
	"RIDE_STATUS_MATCHING":    RIDE_STATUS_MATCHING,
	"RIDE_STATUS_ACCEPTED":    RIDE_STATUS_ACCEPTED,
	"RIDE_STATUS_ARRIVED":     RIDE_STATUS_ARRIVED,
	"RIDE_STATUS_IN_PROGRESS": RIDE_STATUS_IN_PROGRESS,
	"RIDE_STATUS_COMPLETED":   RIDE_STATUS_COMPLETED,
	"RIDE_STATUS_CANCELLED":   RIDE_STATUS_CANCELLED,
}

func ConvertRideStatus(input string) RideStatus {
	// Normalize input: viết hoa và xóa khoảng trắng thừa để tránh lỗi vặt
	s := strings.ToUpper(strings.TrimSpace(input))

	if status, ok := rideStatusMap[s]; ok {
		return status
	}

	return RIDE_STATUS_UNSPECIFIED
}

func ConvertPostgisRideStatus(postgisRideStatus string) RideStatus {
	// Normalize input: viết hoa và xóa khoảng trắng thừa để tránh lỗi vặt
	s := strings.ToUpper(strings.TrimSpace(postgisRideStatus))

	if status, ok := rideStatusMapShorten[s]; ok {
		return status
	}

	return RIDE_STATUS_UNSPECIFIED
}

// var rideStatusMapping = map[string]RideStatus{
// 	"USER_STATUS_WAITING":      USER_STATUS_WAITING,
// 	"USER_STATUS_WITH_RIDE":    USER_STATUS_WITH_RIDE,
// 	"USER_STATUS_DROPPING_OFF": USER_STATUS_DROPPING_OFF,
// }

// func ConvertToRideStatus(s string) RideStatus {
// 	data, ok := userStatusMapping[s]
// 	if !ok {
// 		return USER_STATUS_WAITING
// 	}

// 	return data
// }
