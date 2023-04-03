package services

import (
	"schedulii/src/models"
)

type EventService struct {
	repository EventRepositor
}

type EventRepositor interface {
	CreateEvent(event models.Event) error
	ReadEvent(event models.Event) (models.Event, error)
	UpdateEvent(event models.Event) error
}

func NewEventService(repository EventRepositor) *EventService {
	return &EventService{
		repository: repository,
	}
}

func (es *EventService) CreateEvent(event models.Event) error {
	err := es.repository.CreateEvent(event)
	if err != nil {
		return err
	}
	return nil
}

func (es *EventService) ReadEvent(event models.Event) (models.Event, error) {
	event, err := es.repository.ReadEvent(event)
	if err != nil {
		return event, err
	}
	return event, nil
}
