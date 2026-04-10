package models

import "gorm.io/gorm"

type Appointment struct {
	gorm.Model
	Date     string `json:"date"`
	Time     string `json:"time"`
	UserID   uint   `json:"user_id"`
	DoctorID uint   `json:"doctor_id"`
}
