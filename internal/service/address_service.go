package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	apperrors "github.com/mrbayss/Go-Commerce/internal/domain"
	"github.com/mrbayss/Go-Commerce/internal/entity"
	"github.com/mrbayss/Go-Commerce/internal/model"
	"github.com/mrbayss/Go-Commerce/internal/repository"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type AddressService interface {
	List(ctx context.Context, userID uuid.UUID, page, limit int) ([]model.AddressRes, int64, error)
	Create(ctx context.Context, userID uuid.UUID, request model.CreateAddressReq) (*model.AddressRes, error)
	Update(ctx context.Context, userID, addressID uuid.UUID, request model.UpdateAddressReq) (*model.AddressRes, error)
	Delete(ctx context.Context, userID, addressID uuid.UUID) error
}

type addressService struct {
	AddrRepo   repository.AddressRepository
	Log        *logrus.Logger
	Validation *validator.Validate
}

func NewAddressService(
	addrRepo repository.AddressRepository,
	log *logrus.Logger,
	validation *validator.Validate,
) AddressService {
	return &addressService{
		AddrRepo:   addrRepo,
		Log:        log,
		Validation: validation,
	}
}

func (as *addressService) List(ctx context.Context, userID uuid.UUID, page, limit int) ([]model.AddressRes, int64, error) {
	log := serviceLogger(ctx, as.Log, "List").WithField("user_id", userID.String())

	addresses, total, err := as.AddrRepo.ListByUser(ctx, userID, page, limit)
	if err != nil {
		log.WithError(err).Error("failed to list addresses")
		return nil, 0, apperrors.Wrap(err, http.StatusInternalServerError, "failed to list addresses")
	}

	res := make([]model.AddressRes, 0, len(addresses))
	for i := range addresses {
		res = append(res, *addressResponse(&addresses[i]))
	}
	return res, total, nil
}

func (as *addressService) Create(ctx context.Context, userID uuid.UUID, request model.CreateAddressReq) (*model.AddressRes, error) {
	log := serviceLogger(ctx, as.Log, "Create").WithField("user_id", userID.String())

	if err := validateStruct(log, as.Validation, request); err != nil {
		return nil, err
	}

	var label *string
	if request.Label != nil {
		if trimmed := strings.TrimSpace(*request.Label); trimmed != "" {
			label = &trimmed
		}
	}

	country := "Indonesia"
	if request.Country != nil {
		if trimmed := strings.TrimSpace(*request.Country); trimmed != "" {
			country = trimmed
		}
	}

	addr := &entity.Address{
		UserID:        userID,
		Label:         label,
		RecipientName: strings.TrimSpace(request.RecipientName),
		Phone:         strings.TrimSpace(request.Phone),
		Street:        strings.TrimSpace(request.Street),
		Province:      strings.TrimSpace(request.Province),
		City:          strings.TrimSpace(request.City),
		District:      strings.TrimSpace(request.District),
		PostalCode:    strings.TrimSpace(request.PostalCode),
		Country:       country,
		IsDefault:     request.IsDefault,
	}

	created, err := as.AddrRepo.CreateWithDefault(ctx, addr)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperrors.Wrap(nil, http.StatusConflict, "address already exists")
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("user not found")
			return nil, apperrors.Wrap(nil, http.StatusNotFound, "user not found")
		}
		log.WithError(err).Error("failed to create address")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to create address")
	}

	log.Info("address created")
	return addressResponse(created), nil
}

func (as *addressService) Update(ctx context.Context, userID, addressID uuid.UUID, request model.UpdateAddressReq) (*model.AddressRes, error) {
	log := serviceLogger(ctx, as.Log, "Update").WithField("address_id", addressID.String())

	existing, err := as.ownedAddress(ctx, log, userID, addressID)
	if err != nil {
		return nil, err
	}

	fields := make(map[string]any, 10)
	makeDefault := false

	if request.Label != nil {
		label := strings.TrimSpace(*request.Label)
		request.Label = &label
		if label == "" {
			fields["label"] = nil
		} else {
			fields["label"] = label
		}
	}
	if request.RecipientName != nil {
		name := strings.TrimSpace(*request.RecipientName)
		request.RecipientName = &name
		fields["recipient_name"] = name
	}
	if request.Phone != nil {
		phone := strings.TrimSpace(*request.Phone)
		request.Phone = &phone
		fields["phone"] = phone
	}
	if request.Street != nil {
		street := strings.TrimSpace(*request.Street)
		request.Street = &street
		fields["street"] = street
	}
	if request.Province != nil {
		province := strings.TrimSpace(*request.Province)
		request.Province = &province
		fields["province"] = province
	}
	if request.City != nil {
		city := strings.TrimSpace(*request.City)
		request.City = &city
		fields["city"] = city
	}
	if request.District != nil {
		district := strings.TrimSpace(*request.District)
		request.District = &district
		fields["district"] = district
	}
	if request.PostalCode != nil {
		postalCode := strings.TrimSpace(*request.PostalCode)
		request.PostalCode = &postalCode
		fields["postal_code"] = postalCode
	}
	if request.Country != nil {
		country := strings.TrimSpace(*request.Country)
		request.Country = &country
		fields["country"] = country
	}
	if request.IsDefault != nil {
		if *request.IsDefault {
			// Handled transactionally in the repository so the previous
			// default is released atomically.
			makeDefault = true
		} else {
			if existing.IsDefault {
				return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity,
					"cannot unset default address; set another address as default first")
			}
			fields["is_default"] = false
		}
	}

	if len(fields) == 0 && !makeDefault {
		return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "no fields to update")
	}

	if err := validateStruct(log, as.Validation, request); err != nil {
		return nil, err
	}

	if err := as.AddrRepo.UpdateOwned(ctx, userID, addressID, fields, makeDefault); err != nil {
		if errors.Is(err, repository.ErrAddressNotFound) || errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.Wrap(nil, http.StatusNotFound, "address not found")
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperrors.Wrap(nil, http.StatusConflict, "address already exists")
		}
		log.WithError(err).Error("failed to update address")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to update address")
	}

	updated, err := as.AddrRepo.GetOwnedByID(ctx, userID, addressID)
	if err != nil {
		log.WithError(err).Error("failed to retrieve updated address")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to update address")
	}

	log.Info("address updated")
	return addressResponse(updated), nil
}

func (as *addressService) Delete(ctx context.Context, userID, addressID uuid.UUID) error {
	log := serviceLogger(ctx, as.Log, "Delete").WithField("address_id", addressID.String())

	if err := as.AddrRepo.DeleteOwnedChecked(ctx, userID, addressID); err != nil {
		if errors.Is(err, repository.ErrDefaultAddress) {
			return apperrors.Wrap(nil, http.StatusConflict,
				"cannot delete default address while other addresses exist")
		}
		if errors.Is(err, repository.ErrAddressNotFound) || errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.Wrap(nil, http.StatusNotFound, "address not found")
		}
		log.WithError(err).Error("failed to delete address")
		return apperrors.Wrap(err, http.StatusInternalServerError, "failed to delete address")
	}

	log.Info("address deleted")
	return nil
}

// ownedAddress loads an address scoped to its owner. Foreign addresses
// answer 404 so their existence stays private.
func (as *addressService) ownedAddress(ctx context.Context, log *logrus.Entry, userID, addressID uuid.UUID) (*entity.Address, error) {
	addr, err := as.AddrRepo.GetOwnedByID(ctx, userID, addressID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("address not found")
			return nil, apperrors.Wrap(nil, http.StatusNotFound, "address not found")
		}
		log.WithError(err).Error("failed to retrieve address")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to retrieve address")
	}
	return addr, nil
}

func addressResponse(addr *entity.Address) *model.AddressRes {
	return &model.AddressRes{
		ID:            addr.ID,
		UserID:        addr.UserID,
		Label:         addr.Label,
		RecipientName: addr.RecipientName,
		Phone:         addr.Phone,
		Street:        addr.Street,
		Province:      addr.Province,
		City:          addr.City,
		District:      addr.District,
		PostalCode:    addr.PostalCode,
		Country:       addr.Country,
		IsDefault:     addr.IsDefault,
		CreatedAt:     addr.CreatedAt,
		UpdatedAt:     addr.UpdatedAt,
	}
}
