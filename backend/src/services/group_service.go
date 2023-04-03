package services

import (
	"schedulii/src/models"
)

type GroupService struct {
	repository GroupRepositor
}

type GroupRepositor interface {
	CreateGroup(group models.Group) error
	ReadGroup(group models.Group) (models.Group, error)
	UpdateGroup(group models.Group) error
}

func NewGroupService(repository GroupRepositor) *GroupService {
	return &GroupService{
		repository: repository,
	}
}

func (gs *GroupService) CreateGroup(group models.Group) error {
	err := gs.repository.CreateGroup(group)
	if err != nil {
		return err
	}
	return nil
}

func (gs *GroupService) ReadGroup(group models.Group) (models.Group, error) {
	result, err := gs.repository.ReadGroup(group)
	if err != nil {
		return group, err
	}
	return result, nil
}

func (gs *GroupService) UpdateGroup(group models.Group) error {
	err := gs.repository.UpdateGroup(group)
	if err != nil {
		return err
	}
	return nil
}
