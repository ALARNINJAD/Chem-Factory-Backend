package port

import (
	inventorydomain "chem-factory/internal/modules/inventory/domain"
	materialdomain "chem-factory/internal/modules/material/domain"
	"chem-factory/internal/modules/mixer/adapter/http/dto"
	mixdomain "chem-factory/internal/modules/mixer/domain"
	userdomain "chem-factory/internal/modules/user/domain"
	"context"
)

type MixerRepository interface {
	FindByID(ctx context.Context, id uint) (mixdomain.Mix, error)
	Add(ctx context.Context, mixer mixdomain.Mix) error
	DeleteByID(ctx context.Context, id uint) error
	GetByUserID(ctx context.Context, userID uint) ([]mixdomain.Mix, error)
	FindByUserIDIngrID(ctx context.Context, userID, firstID, secID uint) (mixdomain.Mix, error)
}

type UserRepository interface {
	FindUsernameByID(ctx context.Context, id uint) (string, error)
	UpdateLevelXPByID(ctx context.Context, user userdomain.User) error
	FindByID(ctx context.Context, id uint) (userdomain.User, error)
}

type MaterialRepository interface {
	FindNameByID(ctx context.Context, id uint) (string, error)
	FindByIngrID(ctx context.Context, firstID uint, secondID uint) (materialdomain.Material, error)
	Add(ctx context.Context, material materialdomain.Material) error
}

type InventoryRepository interface {
	IncreaseByID(ctx context.Context, id uint, amount int) error
	ReduceByID(ctx context.Context, id uint, amount int) error
	Add(ctx context.Context, inventory inventorydomain.Inventory) error
	DeleteByID(ctx context.Context, id uint) error
	FindByUserIDmatID(ctx context.Context, userID, materialID uint) (inventorydomain.Inventory, error)
}

type Transactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type MixerService interface {
	Mixes(ctx context.Context, userID uint) (dto.MixesResponse, error)
	Mix(ctx context.Context, request dto.MixRequest, userID uint) (dto.MixResponse, error)
	Check(ctx context.Context, request dto.CheckRequest, userID uint) (dto.MixResponse, error)
	Pick(ctx context.Context, request dto.PickRequest, userID uint) (dto.PickResponse, error)
	NewMaterial(ctx context.Context, request dto.NewMaterialRequest, userID uint) (dto.MixResponse, error)
}
