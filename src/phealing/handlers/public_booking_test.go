package handlers

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"PranicServer/models"
)

func TestPublicBookingRequestIgnoresPrivilegedFields(t *testing.T) {
	now := time.Now()
	start := now.Add(48 * time.Hour).Truncate(time.Minute)
	end := start.Add(time.Hour)
	payload := `{
		"start":"` + start.Format(time.RFC3339) + `",
		"end":"` + end.Format(time.RFC3339) + `",
		"title":"  Healing session  ",
		"status":"approved",
		"consent":true,
		"healers":[{"id":7,"personId":99,"isStaff":true}],
		"attendees":[{
			"id":123,
			"firstName":" Ana ",
			"lastName":" Silva ",
			"email":" ANA@EXAMPLE.COM ",
			"phone":" +123 ",
			"isStaff":true,
			"isActive":false
		}]
	}`
	var req publicBookingRequest
	if err := json.Unmarshal([]byte(payload), &req); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	schedule, err := req.toSchedule(now)
	if err != nil {
		t.Fatalf("toSchedule: %v", err)
	}
	if schedule.Status != models.ScheduleStatusPending {
		t.Fatalf("status = %q, want pending", schedule.Status)
	}
	if !schedule.ConsentGiven {
		t.Fatal("consent was not preserved")
	}
	if len(schedule.Healers) != 1 || schedule.Healers[0].ID != 7 {
		t.Fatalf("unexpected healers: %+v", schedule.Healers)
	}
	if len(schedule.Attendees) != 1 {
		t.Fatalf("unexpected attendees: %+v", schedule.Attendees)
	}
	attendee := schedule.Attendees[0]
	if attendee.ID != 0 || attendee.IsStaff || !attendee.IsActive {
		t.Fatalf("privileged attendee fields survived: %+v", attendee)
	}
	if attendee.FirstName != "Ana" || attendee.Email != "ana@example.com" {
		t.Fatalf("attendee was not normalized: %+v", attendee)
	}
}

func TestPublicBookingRequiresConsent(t *testing.T) {
	now := time.Now()
	start := now.Add(48 * time.Hour).Truncate(time.Minute)
	end := start.Add(time.Hour)
	req := publicBookingRequest{
		Healers: []publicBookingHealerRef{{ID: 7}},
		Start:   start,
		End:     end,
		Attendees: []publicBookingAttendee{{
			FirstName: "Ana",
			Email:     "ana@example.com",
		}},
		Consent: false,
	}
	if _, err := req.toSchedule(now); err == nil {
		t.Fatal("expected consent to be required")
	} else if err.Error() != errCodeConsentRequired {
		t.Fatalf("error = %q, want %q", err.Error(), errCodeConsentRequired)
	}
}

func TestPublicBookingRejectsInvalidAttendees(t *testing.T) {
	now := time.Now()
	start := now.Add(72 * time.Hour)
	end := start.Add(time.Hour)
	validHealer := []publicBookingHealerRef{{ID: 1}}

	cases := []struct {
		name      string
		attendees []publicBookingAttendee
	}{
		{
			name:      "missing contact",
			attendees: []publicBookingAttendee{{FirstName: "Ana"}},
		},
		{
			name:      "invalid email",
			attendees: []publicBookingAttendee{{FirstName: "Ana", Email: "not-an-email"}},
		},
		{
			name: "too many attendees",
			attendees: []publicBookingAttendee{
				{FirstName: "A", Email: "a@example.com"},
				{FirstName: "B", Email: "b@example.com"},
				{FirstName: "C", Email: "c@example.com"},
				{FirstName: "D", Email: "d@example.com"},
				{FirstName: "E", Email: "e@example.com"},
				{FirstName: "F", Email: "f@example.com"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := publicBookingRequest{
				Healers:   validHealer,
				Start:     start,
				End:       end,
				Attendees: tc.attendees,
				Consent:   true,
			}
			if _, err := req.toSchedule(now); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestPublicBookingSummaryExcludesAttendeePII(t *testing.T) {
	schedule := models.Schedule{
		ID:     42,
		Title:  "Session",
		Status: models.ScheduleStatusPending,
		Healers: []models.Healer{{
			ID: 1,
			Person: models.Person{
				FirstName: "Healer",
				LastName:  "One",
				Phone:     "+15550001111",
				Email:     "healer@example.com",
			},
		}},
		Attendees: []models.Person{{
			FirstName: "Ana",
			LastName:  "Silva",
			Email:     "ana@example.com",
			Phone:     "+15550002222",
		}},
	}
	encoded, err := json.Marshal(buildPublicBookingSummary(nil, &schedule))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	output := string(encoded)
	for _, forbidden := range []string{"ana@example.com", "+15550002222", "Ana", "healer@example.com", "+15550001111"} {
		if strings.Contains(output, forbidden) {
			t.Fatalf("public summary leaked %q: %s", forbidden, output)
		}
	}
}

func TestReviewFromRequestIsPending(t *testing.T) {
	review := newReviewFromRequest(reviewRequest{
		TargetType:  models.ReviewTargetHealer,
		TargetID:    4,
		Rating:      5,
		Title:       "  Great  ",
		Comment:     "  Loved it  ",
		AuthorName:  " Ana ",
		AuthorEmail: " ANA@EXAMPLE.COM ",
	})
	if review.IsApproved {
		t.Fatal("new reviews must await moderation")
	}
	if review.Title != "Great" || review.Comment != "Loved it" {
		t.Fatalf("fields were not trimmed: %+v", review)
	}
	if review.AuthorEmail != "ana@example.com" {
		t.Fatalf("email was not normalized: %q", review.AuthorEmail)
	}
}
