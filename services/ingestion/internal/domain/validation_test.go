package domain

import (
	"strings"
	"testing"
	"time"
)

func validJob() Job {
	now := time.Now()

	return Job{
		ID:             "job-123",
		Company:        "Google",
		Title:          "Backend Engineer",
		Description:    "Build scalable backend systems.",
		WorkMode:       WorkModeHybrid,
		EmploymentType: EmploymentTypeFullTime,
		Salary:         nil,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func TestJobValidation(t *testing.T) {
	test := []struct {
		name    string
		mutate  func(*Job)
		wantErr bool
	}{
		{
			name: "valid Job without salary",
			mutate: func(j *Job) {
				j.Salary = nil
			},
			wantErr: false,
		},
		{
			name: "missing job ID",
			mutate: func(j *Job) {
				j.ID = ""
			},
			wantErr: true,
		},
		{
			name: "missing job title",
			mutate: func(j *Job) {
				j.Title = ""
			},
			wantErr: true,
		},
		{
			name: "missing job company",
			mutate: func(j *Job) {
				j.Company = ""
			},
			wantErr: true,
		},
		{
			name: "invalid work mode",
			mutate: func(j *Job) {
				j.WorkMode = WorkMode("remote-ish")
			},
			wantErr: true,
		},
		{
			name: "invalid employment type",
			mutate: func(j *Job) {
				j.EmploymentType = EmploymentType("freelance")
			},
			wantErr: true,
		},
		{
			name: "updated at is before created at",
			mutate: func(j *Job) {
				j.UpdatedAt = j.CreatedAt.Add(-1 * time.Hour)
			},
			wantErr: true,
		},
		{
			name: "missing description",
			mutate: func(j *Job) {
				j.Description = "   "
			},
			wantErr: true,
		},
		{
			name: "missing created at",
			mutate: func(j *Job) {
				j.CreatedAt = time.Time{}
			},
			wantErr: true,
		},
		{
			name: "missing updated at",
			mutate: func(j *Job) {
				j.UpdatedAt = time.Time{}
			},
			wantErr: true,
		},
		{
			name: "posted at is zero",
			mutate: func(j *Job) {
				posted := time.Time{}
				j.PostedAt = &posted
			},
			wantErr: true,
		},
		{
			name: "valid job with posted at and salary",
			mutate: func(j *Job) {
				posted := j.CreatedAt
				salary := validSalary()
				j.PostedAt = &posted
				j.Salary = &salary
			},
			wantErr: false,
		},
		{
			name: "invalid salary",
			mutate: func(j *Job) {
				salary := SalaryRange{Currency: "USD", Period: SalaryPeriodYear}
				j.Salary = &salary
			},
			wantErr: true,
		},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			job := validJob()
			tt.mutate(&job)
			err := job.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Job.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEmploymentTypeValidation(t *testing.T) {
	tests := []struct {
		name    string
		input   EmploymentType
		wantErr bool
	}{
		{
			name:    "valid employment type",
			input:   EmploymentTypeFullTime,
			wantErr: false,
		},
		{
			name:    "invalid employment type",
			input:   EmploymentType("freelance"),
			wantErr: true,
		},
		{
			name:    "empty empoyment type",
			input:   EmploymentType(""),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input.IsValid()
			want := !tt.wantErr
			if got != want {
				t.Errorf("IsValid() = %v, want %v", got, want)
			}
		})
	}
}

func TestJobSourceTypeValidation(t *testing.T) {
	tests := []struct {
		name       string
		SourceName SourceType
		want       bool
	}{
		{
			name:       "valid source greenhouse",
			SourceName: SourceTypeGreenHouse,
			want:       true,
		}, {
			name:       "valid source Lever",
			SourceName: SourceTypeLever,
			want:       true,
		}, {
			name:       "valid source company",
			SourceName: SourceTypeCompany,
			want:       true,
		}, {
			name:       "valid source type Unknown",
			SourceName: SourceTypeUnknown,
			want:       true,
		}, {
			name:       "source type LinkedIn",
			SourceName: SourceType("LinkedIn"),
			want:       false,
		},
		{
			name:       "empty source Type",
			SourceName: SourceType(" "),
			want:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.SourceName.IsValid()
			if got != tt.want {
				t.Errorf("Got source Type : %v, want : %v", got, tt.want)
			}
		})
	}
}

func TestWorkModeValidation(t *testing.T) {
	tests := []struct {
		name  string
		input WorkMode
		want  bool
	}{
		{name: "remote", input: WorkModeRemote, want: true},
		{name: "hybrid", input: WorkModeHybrid, want: true},
		{name: "onsite", input: WorkModeOnsite, want: true},
		{name: "unknown", input: WorkModeUnknown, want: true},
		{name: "invalid", input: WorkMode("remote-ish"), want: false},
		{name: "empty", input: WorkMode(""), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSalaryPeriodValidation(t *testing.T) {
	tests := []struct {
		name  string
		input SalaryPeriod
		want  bool
	}{
		{name: "hour", input: SalaryPeriodHour, want: true},
		{name: "day", input: SalaryPeriodDay, want: true},
		{name: "week", input: SalaryPeriodWeek, want: true},
		{name: "month", input: SalaryPeriodMonth, want: true},
		{name: "year", input: SalaryPeriodYear, want: true},
		{name: "invalid", input: SalaryPeriod("quarter"), want: false},
		{name: "empty", input: SalaryPeriod(""), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSalaryRangeValidation(t *testing.T) {
	tests := []struct {
		name    string
		salary  SalaryRange
		wantErr string
	}{
		{
			name:    "valid range",
			salary:  validSalary(),
			wantErr: "",
		},
		{
			name:    "minimum only",
			salary:  SalaryRange{Min: int64Ptr(100), Currency: "USD", Period: SalaryPeriodHour},
			wantErr: "",
		},
		{
			name:    "maximum only",
			salary:  SalaryRange{Max: int64Ptr(200), Currency: "EUR", Period: SalaryPeriodMonth},
			wantErr: "",
		},
		{
			name:    "no bounds",
			salary:  SalaryRange{Currency: "USD", Period: SalaryPeriodYear},
			wantErr: "at least one bound",
		},
		{
			name:    "negative minimum",
			salary:  SalaryRange{Min: int64Ptr(-1), Currency: "USD", Period: SalaryPeriodYear},
			wantErr: "minimum salary cannot be negative",
		},
		{
			name:    "negative maximum",
			salary:  SalaryRange{Max: int64Ptr(-1), Currency: "USD", Period: SalaryPeriodYear},
			wantErr: "maximum salary cannot be negative",
		},
		{
			name:    "minimum exceeds maximum",
			salary:  SalaryRange{Min: int64Ptr(200), Max: int64Ptr(100), Currency: "USD", Period: SalaryPeriodYear},
			wantErr: "cannot exceed maximum",
		},
		{
			name:    "missing currency",
			salary:  SalaryRange{Min: int64Ptr(100), Currency: "  ", Period: SalaryPeriodYear},
			wantErr: "currency is required",
		},
		{
			name:    "invalid period",
			salary:  SalaryRange{Min: int64Ptr(100), Currency: "USD", Period: SalaryPeriod("quarter")},
			wantErr: "invalid salary period",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.salary.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Validate() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate() error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestJobSourceValidation(t *testing.T) {
	externalID := "gh-99"

	tests := []struct {
		name    string
		mutate  func(*JobSource)
		wantErr string
	}{
		{
			name:    "valid source without external id",
			mutate:  func(s *JobSource) {},
			wantErr: "",
		},
		{
			name: "valid source with external id",
			mutate: func(s *JobSource) {
				s.ExternalID = &externalID
			},
			wantErr: "",
		},
		{
			name: "missing source id",
			mutate: func(s *JobSource) {
				s.ID = " "
			},
			wantErr: "job source ID is required",
		},
		{
			name: "missing job id",
			mutate: func(s *JobSource) {
				s.JobID = ""
			},
			wantErr: "job ID is required",
		},
		{
			name: "unknown source type",
			mutate: func(s *JobSource) {
				s.Source = SourceTypeUnknown
			},
			wantErr: "invalid or unknown source type",
		},
		{
			name: "invalid source type",
			mutate: func(s *JobSource) {
				s.Source = SourceType("LinkedIn")
			},
			wantErr: "invalid or unknown source type",
		},
		{
			name: "empty external id",
			mutate: func(s *JobSource) {
				empty := "  "
				s.ExternalID = &empty
			},
			wantErr: "external ID cannot be empty",
		},
		{
			name: "invalid url",
			mutate: func(s *JobSource) {
				s.OriginalURL = "not-a-url"
			},
			wantErr: "invalid original URL",
		},
		{
			name: "missing payload",
			mutate: func(s *JobSource) {
				s.RawPayload = nil
			},
			wantErr: "raw payload is required",
		},
		{
			name: "missing first seen",
			mutate: func(s *JobSource) {
				s.FirstSeenAt = time.Time{}
			},
			wantErr: "source timestamps are required",
		},
		{
			name: "missing last seen",
			mutate: func(s *JobSource) {
				s.LastSeenAt = time.Time{}
			},
			wantErr: "source timestamps are required",
		},
		{
			name: "last seen before first seen",
			mutate: func(s *JobSource) {
				s.LastSeenAt = s.FirstSeenAt.Add(-time.Minute)
			},
			wantErr: "last seen cannot be before first seen",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := validJobSource()
			tt.mutate(&source)
			err := source.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Validate() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate() error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		wantErr string
	}{
		{name: "https", rawURL: "https://example.com/jobs/1", wantErr: ""},
		{name: "http", rawURL: "http://example.com/jobs/1", wantErr: ""},
		{name: "empty", rawURL: "", wantErr: "invalid URL"},
		{name: "missing scheme", rawURL: "example.com/jobs", wantErr: "invalid URL"},
		{name: "unsupported scheme", rawURL: "ftp://example.com/jobs", wantErr: "HTTP or HTTPS"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUrl(tt.rawURL)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("ValidateUrl() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ValidateUrl() error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func validSalary() SalaryRange {
	return SalaryRange{
		Min:      int64Ptr(120000),
		Max:      int64Ptr(180000),
		Currency: "USD",
		Period:   SalaryPeriodYear,
	}
}

func validJobSource() JobSource {
	now := time.Now()
	return JobSource{
		ID:          "source-1",
		JobID:       "job-123",
		Source:      SourceTypeGreenHouse,
		OriginalURL: "https://boards.greenhouse.io/acme/jobs/1",
		RawPayload:  []byte(`{"id":1}`),
		FirstSeenAt: now,
		LastSeenAt:  now,
	}
}

func int64Ptr(n int64) *int64 {
	return &n
}
