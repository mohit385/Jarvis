package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func (e EmploymentType) IsValid() bool {
	switch e {
	case EmploymentTypeFullTime,
		EmploymentTypeContract,
		EmploymentTypeUnknown,
		EmploymentTypeInternship:
		return true
	default:
		return false
	}
}

func (w WorkMode) IsValid() bool {
	switch w {
	case WorkModeRemote,
		WorkModeHybrid,
		WorkModeOnsite,
		WorkModeUnknown:
		return true
	default:
		return false
	}
}

func (s SalaryPeriod) IsValid() bool {
	switch s {
	case SalaryPeriodHour,
		SalaryPeriodDay,
		SalaryPeriodWeek,
		SalaryPeriodMonth,
		SalaryPeriodYear:
		return true
	default:
		return false
	}
}

func (s SalaryRange) Validate() error {
	if s.Min == nil && s.Max == nil {
		return errors.New("salary must have at least one bound")
	}

	if s.Min != nil && *s.Min < 0 {
		return errors.New("minimum salary cannot be negative")
	}

	if s.Max != nil && *s.Max < 0 {
		return errors.New("maximum salary cannot be negative")
	}

	if s.Min != nil && s.Max != nil && *s.Min > *s.Max {
		return errors.New("minimum salary cannot exceed maximum salary")
	}

	if strings.TrimSpace(s.Currency) == "" {
		return errors.New("salary currency is required")
	}

	if !s.Period.IsValid() {
		return errors.New("invalid salary period")
	}

	return nil
}

func (j Job) Validate() error {
	if strings.TrimSpace(j.ID) == "" {
		return errors.New("job ID is required")
	}

	if strings.TrimSpace(j.Company) == "" {
		return errors.New("company is required")
	}

	if strings.TrimSpace(j.Title) == "" {
		return errors.New("job title is required")
	}

	if strings.TrimSpace(j.Description) == "" {
		return errors.New("job description is required")
	}

	if !j.WorkMode.IsValid() {
		return errors.New("invalid work mode")
	}

	if !j.EmploymentType.IsValid() {
		return errors.New("invalid employment type")
	}

	if j.Salary != nil {
		if err := j.Salary.Validate(); err != nil {
			return fmt.Errorf("invalid salary: %w", err)
		}
	}

	if j.CreatedAt.IsZero() {
		return errors.New("created at is required")
	}

	if j.UpdatedAt.IsZero() {
		return errors.New("updated at is required")
	}

	if j.UpdatedAt.Before(j.CreatedAt) {
		return errors.New("updated at cannot be before created at")
	}

	if j.PostedAt != nil && j.PostedAt.IsZero() {
		return errors.New("posted at cannot be zero")
	}

	return nil
}

func (s SourceType) IsValid() bool {
	switch s {
	case SourceTypeGreenHouse,
		SourceTypeLever,
		SourceTypeCompany,
		SourceTypeUnknown:
		return true
	default:
		return false
	}
}

func (s JobSource) Validate() error {
	if strings.TrimSpace(s.ID) == "" {
		return errors.New("job source ID is required")
	}

	if strings.TrimSpace(s.JobID) == "" {
		return errors.New("job ID is required")
	}

	if !s.Source.IsValid() || s.Source == SourceTypeUnknown {
		return errors.New("invalid or unknown source type")
	}

	if s.ExternalID != nil && strings.TrimSpace(*s.ExternalID) == "" {
		return errors.New("external ID cannot be empty when provided")
	}

	if err := ValidateUrl(s.OriginalURL); err != nil {
		return fmt.Errorf("invalid original URL: %w", err)
	}

	if len(s.RawPayload) == 0 {
		return errors.New("raw payload is required")
	}

	if s.FirstSeenAt.IsZero() || s.LastSeenAt.IsZero() {
		return errors.New("source timestamps are required")
	}

	if s.LastSeenAt.Before(s.FirstSeenAt) {
		return errors.New("last seen cannot be before first seen")
	}

	return nil
}

func ValidateUrl(rawUrl string) error {
	parsed, err := url.ParseRequestURI(rawUrl)
	if err != nil {
		return errors.New("invalid URL")
	}

	if parsed.Host == "" {
		return errors.New("URL must have a scheme and host")
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return errors.New("URL must use HTTP or HTTPS")
	}

	return nil
}
