package model

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type EventStatus string

const (
	EventStatusVoting      EventStatus = "voting"
	EventStatusConfirmed   EventStatus = "confirmed"
	EventStatusOpen        EventStatus = "open"
	EventStatusPaymentOpen EventStatus = "payment_open"
	EventStatusCompleted   EventStatus = "completed"
	EventStatusCancelled   EventStatus = "cancelled"
)

type EventVisibility string

const (
	EventVisibilityPublic     EventVisibility = "public"
	EventVisibilityInviteOnly EventVisibility = "invite_only"
)

type Event struct {
	ID                 string          `json:"id" gorm:"primaryKey;type:uuid"`
	CreatedBy          string          `json:"created_by" gorm:"type:uuid;not null"`
	Title              string          `json:"title" gorm:"not null"`
	Description        string          `json:"description"`
	Status             EventStatus     `json:"status" gorm:"not null;default:'voting'"`
	Visibility         EventVisibility `json:"visibility" gorm:"type:varchar(20);not null;default:'invite_only'"`
	ChosenOptionID     *string         `json:"chosen_option_id,omitempty" gorm:"type:uuid"`
	PlayerCap          *int            `json:"player_cap"`
	RegistrationClosed bool            `json:"registration_closed" gorm:"not null;default:false"`
	VotingDeadline     *time.Time      `json:"voting_deadline"`
	ShareToken         string          `json:"share_token" gorm:"uniqueIndex;not null"`
	CreatedAt          time.Time       `json:"created_at"`
	CancelledAt        *time.Time      `json:"cancelled_at,omitempty"`
	Creator            User            `json:"creator" gorm:"foreignKey:CreatedBy"`
	ChosenOption       *EventOption    `json:"chosen_option,omitempty" gorm:"foreignKey:ChosenOptionID"`
	Images             []EventImage    `json:"images,omitempty" gorm:"foreignKey:EventID"`
}

type CreateEventRequest struct {
	Title                     string                      `json:"title" validate:"required"`
	Description               string                      `json:"description"`
	Visibility                EventVisibility             `json:"visibility" validate:"omitempty,oneof=public invite_only"`
	PlayerCap                 *int                        `json:"player_cap"`
	SkipVoting                bool                        `json:"skip_voting"`
	VotingDeadline            *time.Time                  `json:"voting_deadline"`
	ImageURLs                 []string                    `json:"image_urls"`
	CreateEventOptionRequests []*CreateEventOptionRequest `json:"options" validate:"required,dive"`
}

type UpdateEventStatusRequest struct {
	Status EventStatus `json:"status" validate:"required"`
}

type UpdateEventRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type UpdateEventRegistrationRequest struct {
	PlayerCap          *int `json:"player_cap"`
	RegistrationClosed bool `json:"registration_closed"`
}

type UpdateEventChosenOptionRequest struct {
	OptionID string `json:"option_id" validate:"required"`
}

type UpdateEventScheduleRequest struct {
	VenueID   string    `json:"venue_id" validate:"required"`
	Date      time.Time `json:"date" validate:"required"`
	StartTime string    `json:"start_time" validate:"required"`
	EndTime   string    `json:"end_time" validate:"required"`
	Note      string    `json:"note" validate:"required"`
}

// EventSummary is used for dashboard list with status-specific info
type EventSummary struct {
	Event
	// For voting status
	TotalVotes int64 `json:"total_votes,omitempty"`
	// For open/confirmed status
	ParticipantCount int64  `json:"participant_count,omitempty"`
	VenueName        string `json:"venue_name,omitempty"`
	EventDate        string `json:"event_date,omitempty"`
	EventTime        string `json:"event_time,omitempty"`
	// For payment status
	PendingCount   int64 `json:"pending_count,omitempty"`
	ClaimedCount   int64 `json:"claimed_count,omitempty"`
	ConfirmedCount int64 `json:"confirmed_count,omitempty"`
	// MyStatus is the profile owner's derived status in this event
	// (paid, unpaid, claimed, confirmed or cancelled). Only set when the
	// requester is viewing their own participated events.
	MyStatus string `json:"my_status,omitempty"`
}

// Derived participant statuses for the My Events filter. One status per
// event so filter counts add up to the total.
const (
	MyStatusPaid      = "paid"
	MyStatusUnpaid    = "unpaid"
	MyStatusClaimed   = "claimed"
	MyStatusConfirmed = "confirmed"
	MyStatusCancelled = "cancelled"
)

// DeriveMyStatus collapses event status and the participant's payment
// record status into a single filter status. Precedence: a cancelled
// event wins over any payment state, then a confirmed payment, then a
// claimed payment awaiting confirmation, then unpaid (payment pending,
// or payment open/completed with no record yet); anything else is a
// confirmed registration whose payment has not opened.
func DeriveMyStatus(eventStatus EventStatus, paymentStatus string) string {
	switch {
	case eventStatus == EventStatusCancelled:
		return MyStatusCancelled
	case paymentStatus == string(PaymentRecordStatusConfirmed):
		return MyStatusPaid
	case paymentStatus == string(PaymentRecordStatusClaimed):
		return MyStatusClaimed
	case paymentStatus == string(PaymentRecordStatusPending),
		eventStatus == EventStatusPaymentOpen,
		eventStatus == EventStatusCompleted:
		return MyStatusUnpaid
	default:
		return MyStatusConfirmed
	}
}

// ChosenOptionDetails holds venue and time details for chosen option
type ChosenOptionDetails struct {
	Date      string
	StartTime string
	EndTime   string
	VenueName string
}

// PaymentRecordCounts holds counts by status for payment records
type PaymentRecordCounts struct {
	Pending   int64
	Claimed   int64
	Confirmed int64
}

// ListEventsFilter holds filter parameters for listing events
type ListEventsFilter struct {
	Search     string          // Search in title
	Status     EventStatus     // Filter by status
	Visibility EventVisibility // Filter by visibility
	EventDate  string          // Filter by event date (YYYY-MM-DD)
}

// PaginationMode defines the pagination type
type PaginationMode string

const (
	PaginationModePage   PaginationMode = "page"
	PaginationModeCursor PaginationMode = "cursor"
)

// ListEventsRequest holds pagination and filter parameters
type ListEventsRequest struct {
	Mode                  PaginationMode
	Page                  int    // For page-based pagination
	Limit                 int    // Page size or cursor limit
	Cursor                string // For cursor-based pagination (last event ID)
	RequesterUserID       string
	Filter                ListEventsFilter
	ExcludeStaleCancelled bool
}

// ListEventsResponse is the paginated response
type ListEventsResponse struct {
	Events     []*EventSummary `json:"events"`
	Total      int64           `json:"total,omitempty"`       // Total count for page mode
	NextCursor string          `json:"next_cursor,omitempty"` // Next cursor for cursor mode
	HasMore    bool            `json:"has_more,omitempty"`    // For cursor mode
}

type EventRepository interface {
	FindByID(ctx context.Context, id string) (*Event, error)
	FindByShareToken(ctx context.Context, token string) (*Event, error)
	FindByCreatedBy(ctx context.Context, createdBy string) ([]*Event, error)
	FindByParticipantUserID(ctx context.Context, userID string) ([]*Event, error)
	FindVisibleCreatedByUser(ctx context.Context, createdBy string, requesterUserID string) ([]*Event, error)
	FindVisibleParticipatedByUser(ctx context.Context, userID string, requesterUserID string) ([]*Event, error)
	List(ctx context.Context) ([]*Event, error)
	ListPaginated(ctx context.Context, req *ListEventsRequest) ([]*Event, int64, error)
	BulkFetchVoteCounts(ctx context.Context, eventIDs []string) (map[string]int64, error)
	BulkFetchParticipantCounts(ctx context.Context, eventIDs []string) (map[string]int64, error)
	BulkFetchChosenOptionDetails(ctx context.Context, chosenOptionIDs []string) (map[string]*ChosenOptionDetails, error)
	BulkFetchPaymentRecordCounts(ctx context.Context, eventIDs []string) (map[string]*PaymentRecordCounts, error)
	BulkFetchMyPaymentStatuses(ctx context.Context, eventIDs []string, userID string) (map[string]string, error)
	Create(ctx context.Context, event *Event) error
	CreateWithTx(ctx context.Context, tx *gorm.DB, event *Event) error
	Update(ctx context.Context, event *Event) error
	UpdateDetails(ctx context.Context, id string, title *string, description *string) error
	UpdateRegistration(ctx context.Context, id string, playerCap *int, closed bool) error
	UpdateStatus(ctx context.Context, id string, status EventStatus) error
	UpdateStatusWithTx(ctx context.Context, tx *gorm.DB, id string, status EventStatus) error
	UpdateChosenOption(ctx context.Context, id string, optionID string) error
	UpdateChosenOptionWithTx(ctx context.Context, tx *gorm.DB, id string, optionID string) error
	Delete(ctx context.Context, id string) error
}

type EventUsecase interface {
	GetByID(ctx context.Context, id string) (*Event, error)
	GetByShareToken(ctx context.Context, token string) (*Event, error)
	List(ctx context.Context) ([]*Event, error)
	ListForDashboard(ctx context.Context, req *ListEventsRequest) (*ListEventsResponse, error)
	ListPublic(ctx context.Context, req *ListEventsRequest) (*ListEventsResponse, error)
	ListCreatedByUser(ctx context.Context, userID string, requesterUserID string) ([]*EventSummary, error)
	ListParticipatedByUser(ctx context.Context, userID string, requesterUserID string) ([]*EventSummary, error)
	Create(ctx context.Context, userID string, req *CreateEventRequest) (*Event, error)
	Update(ctx context.Context, id string, userID string, req *UpdateEventRequest) (*Event, error)
	UpdateRegistration(ctx context.Context, id, userID string, req *UpdateEventRegistrationRequest) (*Event, error)
	UpdateStatus(ctx context.Context, id string, status EventStatus) error
	UpdateChosenOption(ctx context.Context, id string, optionID string) error
	UpdateSchedule(ctx context.Context, id string, userID string, req *UpdateEventScheduleRequest) error
	UpdateImages(ctx context.Context, id string, userID string, req *UpdateEventImagesRequest) ([]*EventImage, error)
	ListScheduleChangeLogs(ctx context.Context, eventID string, userID string) ([]*EventScheduleChangeLog, error)
	// CheckAndCompleteEvent checks if all payments are confirmed and marks event as completed
	CheckAndCompleteEvent(ctx context.Context, eventID string) error
	Delete(ctx context.Context, id string) error
}
