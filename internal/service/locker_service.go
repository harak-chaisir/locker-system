package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"locker-system/internal/model"
	"locker-system/internal/store"
	"time"
)

type LockerService struct {
	store          *store.MemoryStore
	codeExpiryTime time.Duration
}

func NewLockerService(store *store.MemoryStore, codeExpiry time.Duration) *LockerService {
	return &LockerService{
		store:          store,
		codeExpiryTime: codeExpiry,
	}
}

func (s *LockerService) DepositePackage(pkg *model.Package) (*model.AccessCode, error) {
	locker := s.store.GetAvailableLocket(pkg.RequiredSize)
	if locker == nil {
		return nil, errors.New("No available locker for the package")
	}
	if err := locker.AssignPackage(pkg); err != nil {
		return nil, err
	}

	accessCode := &model.AccessCode{
		Code:       generateCode(),
		LockerID:   locker.ID,
		PackageID:  pkg.ID,
		ExpiryTime: time.Now().Add(s.codeExpiryTime),
		Used:       false,
	}
	s.store.SaveAccessCode(accessCode)
	return accessCode, nil
}

func (s *LockerService) PickupPackage(code string) (*model.Package, error) {
	accessCode := s.store.GetAccessCode(code)
	if accessCode == nil || !accessCode.IsValid() {
		return nil, errors.New("Invalid or expired access code")
	}

	locker := s.store.GetLockerByID(accessCode.LockerID)
	if locker == nil || locker.Package == nil {
		return nil, errors.New("Locker or package not found")
	}
	pkg := locker.Package
	locker.Release()
	accessCode.MarkUsed()
	return pkg, nil
}

func generateCode() string {
	return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
}

// Truly random works accross distributed system
func generateCodeWithUUID() (string, error) {
	bytes := make([]byte, 3)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("Failed to generate ramdom code %w", err)
	}
	num := int(bytes[0])<<16 | int(bytes[1])<<8 | int(bytes[2])
	code := num % 1000000
	return fmt.Sprintf("%06d", code), nil
}
