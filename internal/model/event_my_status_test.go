package model

import "testing"

func TestDeriveMyStatus(t *testing.T) {
	cases := []struct {
		name          string
		eventStatus   EventStatus
		paymentStatus string
		want          string
	}{
		{"cancelled wins over claimed", EventStatusCancelled, "claimed", MyStatusCancelled},
		{"cancelled wins over confirmed payment", EventStatusCancelled, "confirmed", MyStatusCancelled},
		{"cancelled with no payment record", EventStatusCancelled, "", MyStatusCancelled},
		{"completed and paid", EventStatusCompleted, "confirmed", MyStatusPaid},
		{"payment open and paid", EventStatusPaymentOpen, "confirmed", MyStatusPaid},
		{"payment open unpaid", EventStatusPaymentOpen, "pending", MyStatusPending},
		{"payment open claimed awaiting confirmation", EventStatusPaymentOpen, "claimed", MyStatusPending},
		{"payment open no record yet", EventStatusPaymentOpen, "", MyStatusPending},
		{"completed but never paid", EventStatusCompleted, "pending", MyStatusPending},
		{"completed with no record", EventStatusCompleted, "", MyStatusPending},
		{"confirmed event, payment not open", EventStatusConfirmed, "", MyStatusConfirmed},
		{"open event, payment not open", EventStatusOpen, "", MyStatusConfirmed},
		{"voting event", EventStatusVoting, "", MyStatusConfirmed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DeriveMyStatus(tc.eventStatus, tc.paymentStatus); got != tc.want {
				t.Errorf("DeriveMyStatus(%q, %q) = %q, want %q", tc.eventStatus, tc.paymentStatus, got, tc.want)
			}
		})
	}
}
