package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kuayle/kuayle-backend/internal/domain"
)

var ErrInvalidCommercial = errors.New("invalid commercial details")

type CommercialStore interface {
	CommercialBudgetStore
	CommercialTimeStore
	CommercialProgressStore
	CommercialTransferStore
	ListWorkOrders(context.Context, uuid.UUID, uuid.UUID) ([]domain.WorkOrder, error)
	ListWorkOrderActivities(context.Context, uuid.UUID, uuid.UUID) ([]domain.WorkOrderActivity, error)
	GetWorkOrderActuals(context.Context, uuid.UUID, uuid.UUID, string, string) (domain.WorkOrderActuals, error)
	GetWorkOrderEconomics(context.Context, uuid.UUID, uuid.UUID) (domain.WorkOrderEconomics, error)
	UpdateWorkOrderEconomics(context.Context, uuid.UUID, uuid.UUID, domain.WorkOrderEconomicsUpdate) (domain.WorkOrderEconomics, error)
	GetWorkOrderOverview(context.Context, uuid.UUID, uuid.UUID) (domain.WorkOrderOverview, error)
	AddWorkOrderDocument(context.Context, uuid.UUID, uuid.UUID, domain.CommercialDocument) (domain.WorkOrderAttachment, error)
	GetWorkOrderDocument(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (domain.CommercialDocument, error)
	GetWorkOrder(context.Context, uuid.UUID, uuid.UUID) (domain.WorkOrder, error)
	CreateWorkOrder(context.Context, uuid.UUID, domain.WorkOrder) (domain.WorkOrder, error)
	UpdateWorkOrder(context.Context, uuid.UUID, uuid.UUID, func(*domain.WorkOrder) error) (domain.WorkOrder, error)
	SetWorkOrderStatus(context.Context, uuid.UUID, uuid.UUID, domain.WorkOrderStatus) (domain.WorkOrder, error)
	WorkOrderStatusHistory(context.Context, uuid.UUID, uuid.UUID) ([]domain.WorkOrderStatusChange, error)
	DeleteWorkOrderDraft(context.Context, uuid.UUID, uuid.UUID) error
	CommercialAccess(context.Context, uuid.UUID, uuid.UUID) (map[string]bool, error)
	PutDocument(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string, domain.CommercialDocument) error
	GetDocument(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string) (domain.CommercialDocument, error)
	CreateOffer(context.Context, uuid.UUID, domain.CommercialOffer) error
	ListOffers(context.Context, uuid.UUID, uuid.UUID) ([]domain.CommercialOffer, error)
	CreateAgreement(context.Context, uuid.UUID, uuid.UUID, domain.CommercialAgreement, *domain.CommercialOffer) error
	GetTerms(context.Context, uuid.UUID, uuid.UUID) (domain.CommercialTerms, error)
	AddChange(context.Context, uuid.UUID, uuid.UUID, domain.CommercialChange) (domain.CommercialChange, error)
}

type CommercialService struct{ CommercialStore }

func NewCommercialService(store CommercialStore) *CommercialService { return &CommercialService{store} }
func commercialDate(value string) bool {
	_, err := time.Parse(time.DateOnly, value)
	return err == nil && len(value) == 10 && value[:4] != "0000"
}

func prepareOffer(offer *domain.CommercialOffer) error {
	offer.Code = strings.TrimSpace(offer.Code)
	offer.PurchaseOrder = strings.TrimSpace(offer.PurchaseOrder)
	if offer.ClientID == uuid.Nil || offer.Code == "" || len(offer.Code) > 200 || len(offer.PurchaseOrder) > 200 || !commercialDate(offer.AcceptedOn) {
		return ErrInvalidCommercial
	}
	offer.ID = uuid.New()
	return nil
}

func (s *CommercialService) CreateOffer(ctx context.Context, ws uuid.UUID, offer domain.CommercialOffer) (domain.CommercialOffer, error) {
	if err := prepareOffer(&offer); err != nil {
		return offer, err
	}
	return offer, s.CommercialStore.CreateOffer(ctx, ws, offer)
}

const commercialLimit int64 = 100_000_000_000

func (s *CommercialService) CreateAgreement(ctx context.Context, ws, project uuid.UUID, agreement domain.CommercialAgreement, newOffer *domain.CommercialOffer) (domain.CommercialAgreement, error) {
	if newOffer != nil {
		if agreement.OfferID != uuid.Nil {
			return agreement, ErrInvalidCommercial
		}
		if err := prepareOffer(newOffer); err != nil {
			return agreement, err
		}
		agreement.OfferID = newOffer.ID
	}
	if agreement.OfferID == uuid.Nil || (agreement.Model != "fixed" && agreement.Model != "hourly") || agreement.AmountCents <= 0 || agreement.AmountCents > commercialLimit ||
		agreement.BudgetMinutes != nil && (*agreement.BudgetMinutes < 0 || *agreement.BudgetMinutes > commercialLimit) {
		return agreement, ErrInvalidCommercial
	}
	seen := map[uuid.UUID]bool{uuid.Nil: true}
	if agreement.PrimaryContactID != nil {
		seen[*agreement.PrimaryContactID] = true
	}
	if len(agreement.OtherContactIDs) > 100 {
		return agreement, ErrInvalidCommercial
	}
	for _, id := range agreement.OtherContactIDs {
		if seen[id] {
			return agreement, ErrInvalidCommercial
		}
		seen[id] = true
	}
	if agreement.OtherContactIDs == nil {
		agreement.OtherContactIDs = []uuid.UUID{}
	}
	return agreement, s.CommercialStore.CreateAgreement(ctx, ws, project, agreement, newOffer)
}

func (s *CommercialService) AddChange(ctx context.Context, ws, project uuid.UUID, change domain.CommercialChange) (domain.CommercialChange, error) {
	change.Reference = strings.TrimSpace(change.Reference)
	change.Description = strings.TrimSpace(change.Description)
	if !commercialDate(change.ApprovedOn) || change.Reference == "" || len(change.Reference) > 200 || change.Description == "" || len(change.Description) > 4000 ||
		change.AmountDeltaCents > commercialLimit || change.AmountDeltaCents < -commercialLimit || change.MinutesDelta > commercialLimit || change.MinutesDelta < -commercialLimit ||
		(change.RateCents == nil) != (change.EffectiveOn == nil) || (change.RateCents != nil && (*change.RateCents <= 0 || *change.RateCents > commercialLimit || !commercialDate(*change.EffectiveOn))) ||
		(change.RateCents == nil && change.AmountDeltaCents == 0 && change.MinutesDelta == 0) {
		return change, ErrInvalidCommercial
	}
	return s.CommercialStore.AddChange(ctx, ws, project, change)
}
