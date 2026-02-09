package model

type LockerSize int

const (
	Small LockerSize = iota
	Medium
	Large
)

func (s LockerSize) String() string {
	switch s {
	case Small:
		return "SMALL"
	case Medium:
		return "MEDIUM"
	case Large:
		return "LARGE"
	default:
		return "UNKNOWN"
	}
}

type LockerStatus int

const (
	Available LockerStatus = iota
	Occupied
	OutOfService
)

func (s LockerStatus) String() string {
	switch s {
	case Available:
		return "AVAILABLE"
	case Occupied:
		return "OCCUPIED"
	case OutOfService:
		return "OUT OF SERVICE"
	default:
		return "UNKNOWN"
	}
}
