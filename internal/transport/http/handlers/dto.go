package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Frequency   *frequencyDTO     `json:"frequency,omitempty"`
}

type frequencyDTO struct {
	Type          taskdomain.FrequencyType `json:"type"`
	EveryNDays    int                      `json:"every_n_days,omitempty"`
	DayOfMonth    int                      `json:"day_of_month,omitempty"`
	SpecificDates []string                 `json:"specific_dates,omitempty"`
	MonthParity   taskdomain.MonthParity   `json:"month_parity,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Frequency   *frequencyDTO     `json:"frequency,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Frequency:   newFrequencyDTO(task.Frequency),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func newFrequencyDTO(frequency *taskdomain.Frequency) *frequencyDTO {
	if frequency == nil {
		return nil
	}

	return &frequencyDTO{
		Type:          frequency.Type,
		EveryNDays:    frequency.EveryNDays,
		DayOfMonth:    frequency.DayOfMonth,
		SpecificDates: frequency.SpecificDates,
		MonthParity:   frequency.MonthParity,
	}
}

func (f *frequencyDTO) toDomain() *taskdomain.Frequency {
	if f == nil {
		return nil
	}

	return &taskdomain.Frequency{
		Type:          f.Type,
		EveryNDays:    f.EveryNDays,
		DayOfMonth:    f.DayOfMonth,
		SpecificDates: f.SpecificDates,
		MonthParity:   f.MonthParity,
	}
}
