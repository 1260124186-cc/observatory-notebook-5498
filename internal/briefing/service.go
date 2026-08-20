package briefing

import (
	"errors"
	"example.com/observatory-notebook/internal/clock"
	"example.com/observatory-notebook/internal/domain"
	"example.com/observatory-notebook/internal/store"
	"time"
)

type Service struct {
	repo      store.Repository
	validator domain.Validator
	clock     clock.Clock
}

func NewService(r store.Repository, v domain.Validator, c clock.Clock) *Service {
	return &Service{repo: r, validator: v, clock: c}
}
func (s *Service) Compose(from, to time.Time) (domain.Briefing, error) {
	if !from.Before(to) {
		return domain.Briefing{}, errors.New("from must be before to")
	}
	items := store.FilterWindow(s.repo.ListObservations(domain.StatusAccepted), from, to)
	if len(items) == 0 {
		return domain.Briefing{}, errors.New("no accepted observations")
	}
	b := domain.Briefing{ID: domain.StableID("brief", from.String()+to.String(), s.clock.Now()), From: from, To: to, TagCounts: store.CountTags(items), CreatedAt: s.clock.Now()}
	for _, o := range items {
		b.ObservationIDs = append(b.ObservationIDs, o.ID)
	}
	if err := s.repo.CreateBriefing(b); err != nil {
		// 存储冲突如实向上传回，避免调用方误判本次生成成功
		return domain.Briefing{}, err
	}
	return b, nil
}
func (s *Service) Get(id string) (domain.Briefing, error) { return s.repo.GetBriefing(id) }
