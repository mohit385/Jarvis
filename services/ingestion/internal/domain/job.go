package domain

import "time"

type Job struct {
	ID             string         `json:"id"`
	Company        string         `json:"company"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	Location       string         `json:"location"`
	WorkMode       WorkMode       `json:"work_mode"`
	EmploymentType EmploymentType `json:"employment_type"`
	Salary         *SalaryRange   `json:"salary"`
	PostedAt       *time.Time     `json:"posted_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type SalaryRange struct {
	Min      *int64
	Max      *int64
	Currency string
	Period   SalaryPeriod
}

type SalaryPeriod string

const (
	SalaryPeriodHour  SalaryPeriod = "hour"
	SalaryPeriodDay   SalaryPeriod = "day"
	SalaryPeriodWeek  SalaryPeriod = "week"
	SalaryPeriodMonth SalaryPeriod = "month"
	SalaryPeriodYear  SalaryPeriod = "year"
)

type WorkMode string

const (
	WorkModeRemote  WorkMode = "remote"
	WorkModeHybrid  WorkMode = "hybrid"
	WorkModeOnsite  WorkMode = "onsite"
	WorkModeUnknown WorkMode = "unknown"
)

type EmploymentType string

const (
	EmploymentTypeFullTime   EmploymentType = "full_time"
	EmploymentTypeContract   EmploymentType = "contract"
	EmploymentTypeUnknown    EmploymentType = "unknown"
	EmploymentTypeInternship EmploymentType = "internship"
)
