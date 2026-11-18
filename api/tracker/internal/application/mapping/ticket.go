package mapping

import (
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
)

func ToReleaseView(r *domain.Release) *dto.ReleaseView {
	if r == nil {
		return nil
	}

	return &dto.ReleaseView{
		Version:       r.Version,
		PublishedDate: r.PublishedDate,
		URL:           r.URL,
		RecordedBy:    r.RecordedBy,
		RecordedAt:    r.RecordedAt,
	}
}

func ToCycleView(c domain.Cycle, current bool, r *domain.Release) dto.CycleView {
	return dto.CycleView{
		ID:               c.ID,
		Number:           c.Number,
		Current:          current,
		OpenedBy:         c.OpenedBy,
		OpenedAt:         c.OpenedAt,
		Reason:           c.Reason,
		PlanningReason:   c.PlanningReason,
		Deadline:         c.Deadline,
		FirstSubmittedAt: c.FirstSubmittedAt,
		ClosedAt:         c.ClosedAt,
		Release:          ToReleaseView(r),
	}
}

func ToAttemptView(a domain.Attempt) dto.AttemptView {
	v := dto.AttemptView{
		ID:               a.ID,
		CycleID:          a.CycleID,
		Number:           a.Number,
		AuthorID:         a.AuthorID,
		SubmittedAt:      a.SubmittedAt,
		DeadlineSnapshot: a.DeadlineSnapshot,
		Timing:           a.Timing,
		Build:            a.Build,
		Tag:              a.Tag,
		Comment:          a.Comment,
		Links:            []dto.LinkInput{},
	}
	for _, l := range a.Links {
		v.Links = append(v.Links, dto.LinkInput{Kind: l.Kind, URL: l.URL})
	}

	if a.Review != nil {
		v.Review = &dto.ReviewView{
			Result:     a.Review.Result,
			Reason:     a.Review.Reason,
			AuthorID:   a.Review.AuthorID,
			RecordedAt: a.Review.RecordedAt,
		}
	}

	return v
}
