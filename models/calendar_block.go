package models

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
)

type CalendarBlock struct {
	model.Model

	ID        int64     `json:"id"`
	BarberID  int64     `json:"barber_id"`
	Date      date.Date `json:"date"`
	StartHour *string   `json:"start_hour"`
	EndHour   *string   `json:"end_hour"`
	AllDay    bool      `json:"all_day"`
	Barber    *User     `json:"barber,omitzero" model:"belongs_to,foreign_key=barber_id"`
}

func (CalendarBlock) TableName() string {
	return "calendar_blocks"
}
