package port

import (
	inventorydomain "chem-factory/internal/modules/inventory/domain"
	"chem-factory/internal/modules/market/adapter/http/dto"
	marketdomain "chem-factory/internal/modules/market/domain"
	materialdomain "chem-factory/internal/modules/material/domain"
	userdomain "chem-factory/internal/modules/user/domain"
	"context"
)

type UserRepository interface {
	FindUsernameByID(ctx context.Context, id uint) (string, error)
	ReduceBalanceByID(ctx context.Context, id uint, amount int) error
	IncreaseBalanceByID(ctx context.Context, id uint, amount int) error
	UpdateLevelXPByID(ctx context.Context, user userdomain.User) error
	FindByID(ctx context.Context, id uint) (userdomain.User, error)
}

type Transactor interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type MaterialRepository interface {
	FindNameByID(ctx context.Context, id uint) (string, error)
	FindPriceByID(ctx context.Context, id uint) (int, error)
	FindByID(ctx context.Context, id uint) (materialdomain.Material, error)
}

type MarketService interface {
	Export(ctx context.Context) (dto.MarketListResponse, error)
	Buy(ctx context.Context, request dto.BuyRequest, userID uint) (dto.BuyResponse, error)
	SetForSell(ctx context.Context, request dto.SetForSellRequest, userID uint) (dto.SetForSellResponse, error)
}

type MarketRepository interface {
	Export(ctx context.Context) ([]marketdomain.Market, error)
	FindIDByUserIDMatID(ctx context.Context, userID, materialID uint) (uint, error)
	FindByID(ctx context.Context, id uint) (marketdomain.Market, error)
	ReduceAmountByID(ctx context.Context, id uint, amount int) error
	IncreaseAmountByID(ctx context.Context, id uint, amount int) error
	Add(ctx context.Context, market marketdomain.Market) error
	DeleteByID(ctx context.Context, id uint) error
}

type InventoryRepository interface {
	Add(ctx context.Context, inventory inventorydomain.Inventory) error
	IncreaseByID(ctx context.Context, id uint, amount int) error
	ReduceByID(ctx context.Context, id uint, amount int) error
	FindIDByUserIDmatID(ctx context.Context, userID, materialID uint) (uint, error)
	FindByUserIDmatID(ctx context.Context, userID, materialID uint) (inventorydomain.Inventory, error)
	DeleteByID(ctx context.Context, id uint) error
}
