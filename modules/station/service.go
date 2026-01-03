package station

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/mazizf13/mrt-schedules/common/client"
)

// Service interface
type Service interface {
	GetAllStations() (response []StationResponse, err error)
	CheckScheduleByStation(id string) (response []ScheduleResponse, err error)
}

// internal service struct
type service struct {
	client *http.Client
}

// NewService create new service
func NewService() Service {
	return &service{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetAllStations fetch all MRT stations
func (s *service) GetAllStations() (response []StationResponse, err error) {
	url := "https://www.jakartamrt.co.id/id/val/stasiuns"

	byteResponse, err := client.DoRequest(s.client, url)
	if err != nil {
		return nil, err
	}

	var stations []Station
	err = json.Unmarshal(byteResponse, &stations)
	if err != nil {
		return nil, err
	}

	for _, item := range stations {
		response = append(response, item.toStationResponse())
	}

	return response, nil
}

// helper: convert Station to StationResponse
func (s Station) toStationResponse() StationResponse {
	return StationResponse(s)
}

// CheckScheduleByStation fetch schedule for a single station
func (s *service) CheckScheduleByStation(id string) (response []ScheduleResponse, err error) {
	url := "https://www.jakartamrt.co.id/id/val/stasiuns"

	byteResponse, err := client.DoRequest(s.client, url)
	if err != nil {
		return nil, err
	}

	var schedules []Schedule
	err = json.Unmarshal(byteResponse, &schedules)
	if err != nil {
		return nil, err
	}

	// find schedule by station id
	var scheduleSelected Schedule
	for _, item := range schedules {
		if item.StationId == id {
			scheduleSelected = item
			break
		}
	}

	if scheduleSelected.StationId == "" {
		return nil, errors.New("station not found")
	}

	response, err = ConvertDataToResponses(scheduleSelected)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// ConvertDataToResponses convert Schedule struct to ScheduleResponse
func ConvertDataToResponses(schedule Schedule) (responses []ScheduleResponse, err error) {
	const (
		LebakBulusTripName = "Stasiun Lebak Bulus Grab"
		BundaranHITripName = "Stasiun Bundaran HI Bank DKI"
	)

	scheduleLebakBulusParsed, err := ConvertScheduleToTimeFormat(strings.Split(schedule.ScheduleLebakBulus, ","))
	if err != nil {
		return nil, err
	}

	scheduleBundaranHIParsed, err := ConvertScheduleToTimeFormat(strings.Split(schedule.ScheduleBundaranHI, ","))
	if err != nil {
		return nil, err
	}

	// convert to response
	now := time.Now().Format("15.04")
	for _, item := range scheduleLebakBulusParsed {
		if item.Format("15.04") > now {
			responses = append(responses, ScheduleResponse{
				StationName: LebakBulusTripName,
				Time:        item.Format("15:04"),
			})
		}
	}

	for _, item := range scheduleBundaranHIParsed {
		if item.Format("15.04") > now {
			responses = append(responses, ScheduleResponse{
				StationName: BundaranHITripName,
				Time:        item.Format("15:04"),
			})
		}
	}

	return responses, nil
}

// ConvertScheduleToTimeFormat parse []string schedule into []time.Time
func ConvertScheduleToTimeFormat(schedule []string) (responses []time.Time, err error) {
	for _, item := range schedule {
		trimmedTime := strings.TrimSpace(item)
		if trimmedTime == "" {
			continue
		}

		// support format 05:00 or 05:00:00
		var parsedTime time.Time
		if strings.Count(trimmedTime, ":") == 2 {
			parsedTime, err = time.Parse("15:04:05", trimmedTime)
		} else {
			parsedTime, err = time.Parse("15:04", trimmedTime)
		}

		if err != nil {
			return nil, errors.New("invalid time format " + trimmedTime)
		}

		responses = append(responses, parsedTime)
	}

	return responses, nil
}
