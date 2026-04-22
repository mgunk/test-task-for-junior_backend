package task

import "time"

type Status string
type FrequencyType string
type MonthParity string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

const (
	FrequencyDaily        FrequencyType = "daily"
	FrequencyMonthly      FrequencyType = "monthly"
	FrequencySpecificDates FrequencyType = "specific_dates"
	FrequencyMonthParity  FrequencyType = "month_parity"
)

const (
	MonthParityEven MonthParity = "even"
	MonthParityOdd  MonthParity = "odd"
)

type Frequency struct {
	Type         FrequencyType `json:"type"`
	EveryNDays   int           `json:"every_n_days,omitempty"`
	DayOfMonth   int           `json:"day_of_month,omitempty"`
	SpecificDates []string     `json:"specific_dates,omitempty"`
	MonthParity  MonthParity   `json:"month_parity,omitempty"`
}

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	Frequency   *Frequency `json:"frequency,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (f FrequencyType) Valid() bool {
	switch f {
	case FrequencyDaily, FrequencyMonthly, FrequencySpecificDates, FrequencyMonthParity:
		return true
	default:
		return false
	}
}

func (p MonthParity) Valid() bool {
	switch p {
	case MonthParityEven, MonthParityOdd:
		return true
	default:
		return false
	}
}
