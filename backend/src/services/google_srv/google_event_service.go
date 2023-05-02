package google_srv

import (
	"context"
	"log"
	"net/http"
	"time"

	"schedulii/src/models/google_model"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type EventService struct{}

func NewEventService() EventService {
	return EventService{}
}

func (es *EventService) GetCalendarEvents(client *http.Client) []google_model.CalendarEvent {
	svc, err := calendar.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Unable to retrieve Calendar client: %v", err)
	}

	today := time.Now().Format(time.RFC3339)
	furthestDateRetrieved := time.Now().AddDate(0, 1, 0).Format(time.RFC3339)

	// Retrieves the user's events
	events, err := svc.Events.List("primary").ShowDeleted(false).
		SingleEvents(true).TimeMin(today).TimeMax(furthestDateRetrieved).OrderBy("startTime").Do()
	if err != nil {
		log.Fatalf("Unable to retrieve the user's events for the next month: %v", err)
	}

	var calendarEvents []google_model.CalendarEvent
	for _, item := range events.Items {
		ce := google_model.CalendarEvent{
			Summary: item.Summary,
			Start: google_model.EventTime{
				DateTime: item.Start.DateTime,
				TimeZone: item.Start.TimeZone,
			},
			End: google_model.EventTime{
				DateTime: item.End.DateTime,
				TimeZone: item.End.TimeZone,
			},
		}
		calendarEvents = append(calendarEvents, ce)
	}

	return calendarEvents
}
