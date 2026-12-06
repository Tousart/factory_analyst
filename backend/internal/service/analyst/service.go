package analyst

import "context"

type Service struct {
	analystRepo AnalystRepository
	txManager   TxManager
}

func NewService(
	analystRepo AnalystRepository,
	txManager TxManager,
) *Service {
	return &Service{
		analystRepo: analystRepo,
		txManager:   txManager,
	}
}

type AnalystRepository interface {
}

type TxManager interface {
	// Do выполняет fn в одной транзакции. Ошибка из fn откатывает транзакцию.
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
