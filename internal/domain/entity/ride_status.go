package entity

import "strings"

type RideStatus int

const (
	RIDE_STATUS_UNSPECIFIED RideStatus = iota
	RIDE_STATUS_CREATED
	RIDE_STATUS_MATCHING
	RIDE_STATUS_ACCEPTED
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
