package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Frequency:   normalized.Frequency,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Frequency:   normalized.Frequency,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	normalizedFrequency, err := validateFrequency(input.Frequency)
	if err != nil {
		return CreateInput{}, err
	}
	input.Frequency = normalizedFrequency

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	normalizedFrequency, err := validateFrequency(input.Frequency)
	if err != nil {
		return UpdateInput{}, err
	}
	input.Frequency = normalizedFrequency

	return input, nil
}

func validateFrequency(frequency *taskdomain.Frequency) (*taskdomain.Frequency, error) {
	if frequency == nil {
		return nil, nil
	}

	normalized := *frequency
	if !normalized.Type.Valid() {
		return nil, fmt.Errorf("%w: invalid frequency type", ErrInvalidInput)
	}

	switch normalized.Type {
	case taskdomain.FrequencyDaily:
		if normalized.EveryNDays <= 0 {
			return nil, fmt.Errorf("%w: every_n_days must be positive for daily frequency", ErrInvalidInput)
		}
		normalized.DayOfMonth = 0
		normalized.SpecificDates = nil
		normalized.MonthParity = ""
	case taskdomain.FrequencyMonthly:
		if normalized.DayOfMonth < 1 || normalized.DayOfMonth > 30 {
			return nil, fmt.Errorf("%w: day_of_month must be in range 1..30 for monthly frequency", ErrInvalidInput)
		}
		normalized.EveryNDays = 0
		normalized.SpecificDates = nil
		normalized.MonthParity = ""
	case taskdomain.FrequencySpecificDates:
		if len(normalized.SpecificDates) == 0 {
			return nil, fmt.Errorf("%w: specific_dates must not be empty for specific_dates frequency", ErrInvalidInput)
		}

		seen := make(map[string]struct{}, len(normalized.SpecificDates))
		dates := make([]string, 0, len(normalized.SpecificDates))
		for _, rawDate := range normalized.SpecificDates {
			parsed, err := time.Parse(time.DateOnly, strings.TrimSpace(rawDate))
			if err != nil {
				return nil, fmt.Errorf("%w: invalid specific date %q, expected YYYY-MM-DD", ErrInvalidInput, rawDate)
			}

			normalizedDate := parsed.Format(time.DateOnly)
			if _, exists := seen[normalizedDate]; exists {
				continue
			}

			seen[normalizedDate] = struct{}{}
			dates = append(dates, normalizedDate)
		}

		normalized.SpecificDates = dates
		normalized.EveryNDays = 0
		normalized.DayOfMonth = 0
		normalized.MonthParity = ""
	case taskdomain.FrequencyMonthParity:
		if !normalized.MonthParity.Valid() {
			return nil, fmt.Errorf("%w: month_parity must be either even or odd for month_parity frequency", ErrInvalidInput)
		}
		normalized.EveryNDays = 0
		normalized.DayOfMonth = 0
		normalized.SpecificDates = nil
	}

	return &normalized, nil
}
