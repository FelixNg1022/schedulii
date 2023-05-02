package google_srv

import (
	"context"
	"log"
	"net/http"

	"schedulii/src/models/google_model"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type CalendarService struct{}

func NewCalendarService() CalendarService {
	return CalendarService{}
}

func (cs *CalendarService) GetUserCalendarList(client *http.Client) []google_model.Calendar {
	svc, err := calendar.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Unable to retrieve Calendar client: %v", err)
	}

	calendarList, err := svc.CalendarList.List().Do()
	if err != nil {
		log.Fatalf("Unable to retrieve the user's list of calendars: %v", err)
	}

	var calendars []google_model.Calendar
	for _, item := range calendarList.Items {
		ce := google_model.Calendar{
			Id:       item.Id,
			Location: item.Location,
			Summary:  item.Summary,
			TimeZone: item.TimeZone,
		}
		calendars = append(calendars, ce)
	}

	return calendars
}
