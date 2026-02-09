package model

import "time"

type AccessCode struct {
	Code       string
	LockerID   string
	PackageID  string
	ExpiryTime time.Time
	Used       bool
}

func (a *AccessCode) IsValid() bool {
	if a.Used {
		return false
	}
	return time.Now().Before(a.ExpiryTime)
}

func (a *AccessCode) MarkUsed() {
	a.Used = true
}
