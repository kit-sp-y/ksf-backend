package models

import (
	"errors"
	"time"
)


type BoothState interface {
	Assign(booth *Booth, storeID string) error
	Accept(booth *Booth) error
	Reject(booth *Booth) error
}


func setState(booth *Booth, newState BoothState, newStatus Status, storeID *string) {
	booth.state = newState
	booth.Status = newStatus
	booth.StoreId = storeID
	booth.UpdatedAt = time.Now()
}


type FreeState struct{}

func (s *FreeState) Assign(booth *Booth, storeID string) error {
	setState(booth, &PendingState{}, Pending, &storeID)
	return nil
}
func (s *FreeState) Accept(booth *Booth) error {
	return errors.New("cannot accept a free booth")
}
func (s *FreeState) Reject(booth *Booth) error {
	return errors.New("cannot reject a free booth")
}


type PendingState struct{}

func (s *PendingState) Assign(booth *Booth, storeID string) error {
	return errors.New("booth is already pending")
}
func (s *PendingState) Accept(booth *Booth) error {
	setState(booth, &ApprovedState{}, Approved, booth.StoreId)
	return nil
}
func (s *PendingState) Reject(booth *Booth) error {
	setState(booth, &FreeState{}, Free, nil)
	return nil
}


type ApprovedState struct{}

func (s *ApprovedState) Assign(booth *Booth, storeID string) error {
	return errors.New("booth is already approved")
}
func (s *ApprovedState) Accept(booth *Booth) error {
	return errors.New("booth is already approved")
}
func (s *ApprovedState) Reject(booth *Booth) error {
	setState(booth, &FreeState{}, Free, nil)
	return nil
}
