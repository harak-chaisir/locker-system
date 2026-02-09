package main

import (
	"fmt"
	"locker-system/internal/model"
	"locker-system/internal/service"
	"locker-system/internal/store"
	"time"
)

func main() {
	store := store.NewMemoryStore()
	lockerService := service.NewLockerService(store, 49*time.Hour)

	store.AddLocker(&model.Locker{
		ID:     "L1",
		Size:   model.Small,
		Status: model.Available,
	})
	store.AddLocker(&model.Locker{
		ID:     "L2",
		Size:   model.Medium,
		Status: model.Available,
	})
	store.AddLocker(&model.Locker{
		ID:     "L3",
		Size:   model.Large,
		Status: model.Available,
	})

	pkg := &model.Package{
		ID:           "P1",
		RequiredSize: model.Medium,
		CustomerID:   "C1",
	}

	accessCode, err := lockerService.DepositePackage(pkg)
	if err != nil {
		panic(err)
	}

	fmt.Println("Package deposited")
	fmt.Println("Access code: ", accessCode.Code)

	retrivedPkg, err := lockerService.PickupPackage(accessCode.Code)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Package %s picked up successfully\n", retrivedPkg.ID)
}
