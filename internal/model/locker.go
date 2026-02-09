package model

import "errors"

type Locker struct {
	ID      string
	Size    LockerSize
	Status  LockerStatus
	Package *Package
}

func (l *Locker) IsAvailable() bool {
	return l.Status == Available
}

func (l *Locker) AssignPackage(pkg *Package) error {
	if !l.IsAvailable() {
		return errors.New("Locker not available")
	}
	if pkg.RequiredSize > l.Size {
		return errors.New("Package doesnot fit in Locker")
	}

	l.Package = pkg
	l.Status = Occupied
	return nil

}

func (l *Locker) Release() {
	l.Package = nil
	l.Status = Available
}
