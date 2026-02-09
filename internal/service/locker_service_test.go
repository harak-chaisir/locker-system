package service

import (
	"locker-system/internal/model"
	"locker-system/internal/store"
	"testing"
	"time"
)

func setupTestService() *LockerService {
	memStore := store.NewMemoryStore()

	memStore.AddLocker(&model.Locker{
		ID:     "1L",
		Size:   model.Small,
		Status: model.Available,
	})

	memStore.AddLocker(&model.Locker{
		ID:     "2L",
		Size:   model.Medium,
		Status: model.Available,
	})

	return NewLockerService(memStore, 1*time.Hour)
}

func TestDepositeAndPickupPackage_Success(t *testing.T) {
	service := setupTestService()

	pkg := &model.Package{
		ID:           "P1",
		RequiredSize: model.Small,
		CustomerID:   "C1",
	}

	accessCode, err := service.DepositePackage(pkg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if accessCode == nil || accessCode.Code == "" {
		t.Fatalf("expected valid access code, got %v", accessCode)
	}

	retrievedPkg, err := service.PickupPackage(accessCode.Code)
	if err != nil {
		t.Fatalf("expected no error on pickup, got %v", err)
	}
	if retrievedPkg == nil || retrievedPkg.ID != pkg.ID {
		t.Fatalf("expected to retrieve package %v, got %v", pkg, retrievedPkg)
	}
}

func TestDepositPackage_NoLockerAvailable(t *testing.T) {
	memStore := store.NewMemoryStore()

	// Only SMALL locker available
	memStore.AddLocker(&model.Locker{
		ID:     "L1",
		Size:   model.Small,
		Status: model.Available,
	})

	service := NewLockerService(memStore, 1*time.Hour)

	pkg := &model.Package{
		ID:           "PKG-2",
		RequiredSize: model.Medium, // doesn't fit
		CustomerID:   "CUST-2",
	}

	_, err := service.DepositePackage(pkg)
	if err == nil {
		t.Fatal("expected error when no locker is available")
	}
}

func TestPickupPackage_ExpiredAccessCode(t *testing.T) {
	memStore := store.NewMemoryStore()

	memStore.AddLocker(&model.Locker{
		ID:     "L1",
		Size:   model.Medium,
		Status: model.Available,
	})

	service := NewLockerService(memStore, 10*time.Millisecond)

	pkg := &model.Package{
		ID:           "PKG-3",
		RequiredSize: model.Medium,
		CustomerID:   "CUST-3",
	}

	accessCode, err := service.DepositePackage(pkg)
	if err != nil {
		t.Fatalf("unexpected error during deposit: %v", err)
	}

	// Wait for expiry
	time.Sleep(20 * time.Millisecond)

	_, err = service.PickupPackage(accessCode.Code)
	if err == nil {
		t.Fatal("expected error due to expired access code")
	}
}

func TestPickupPackage_AccessCodeReuse(t *testing.T) {
	service := setupTestService()

	pkg := &model.Package{
		ID:           "PKG-4",
		RequiredSize: model.Small,
		CustomerID:   "CUST-4",
	}

	accessCode, err := service.DepositePackage(pkg)
	if err != nil {
		t.Fatalf("unexpected error during deposit: %v", err)
	}

	// First pickup should succeed
	_, err = service.PickupPackage(accessCode.Code)
	if err != nil {
		t.Fatalf("unexpected error during first pickup: %v", err)
	}

	// Second pickup should fail
	_, err = service.PickupPackage(accessCode.Code)
	if err == nil {
		t.Fatal("expected error when reusing access code")
	}
}
