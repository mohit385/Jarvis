package domain

import "time"

type JobSource struct {
	ID          string
	JobID       string
	Source      SourceType
	ExternalID  *string
	OriginalURL string
	RawPayload  []byte
	FirstSeenAt time.Time
	LastSeenAt  time.Time
}

type SourceType string

const (
	SourceTypeGreenHouse SourceType = "greenhouse"
	SourceTypeLever      SourceType = "lever"
	SourceTypeCompany    SourceType = "company_careers"
	SourceTypeUnknown    SourceType = "unknown"
)
