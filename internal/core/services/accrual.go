package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
)

const (
	RegisterOrderBufferSize int           = 100
	UpdatersPoolSize                      = 5
	RegistrationInterval    time.Duration = 5 * time.Second
	CheckingInterval        time.Duration = 20 * time.Second
	MaxGetStatusAttempts    int           = 3
)

type OrderDescription struct {
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type OrderRegistration struct {
	Order string             `json:"order"`
	Goods []OrderDescription `json:"goods"`
}

type AccrualRepository interface {
	GetNewOrders(context.Context) ([]string, error)
	UpdateAccrual(context.Context, domain.AccrualUpdate) error
}

type AccrualClient struct {
	sender     *http.Client
	address    string
	orderCh    chan string
	repository AccrualRepository
	logger     ports.Logger
}

func NewAccrualClient(
	accrualURI string,
	repository AccrualRepository,
	httpClient *http.Client,
	logger ports.Logger,
) *AccrualClient {
	client := &AccrualClient{
		sender:     httpClient,
		address:    accrualURI,
		orderCh:    make(chan string, RegisterOrderBufferSize),
		repository: repository,
		logger:     logger,
	}

	var updaters sync.WaitGroup
	for i := range UpdatersPoolSize {
		workerID := i
		updaters.Add(1)
		go func() {
			defer updaters.Done()
			client.updateAccrual(context.Background(), client.orderCh, workerID)
		}()
	}
	go func() {
		updaters.Wait()
	}()
	return client
}

func (a *AccrualClient) updateAccrual(ctx context.Context, ch chan string, workerID int) {
	for {
		select {
		case orderNumber := <-ch:
			accrualStatus, err := a.GetAccrualStatus(ctx, orderNumber)
			if err != nil {
				if errors.Is(err, domain.ErrOrderNotRegisteredYet) {
					a.logger.Error(err.Error())
				}
			}
			err = a.repository.UpdateAccrual(ctx, accrualStatus)
			if err != nil {
				a.logger.Error(err.Error())
			}
		case <-ctx.Done():
			a.logger.Info(fmt.Sprintf("worker %d finished", workerID))
			return
		}
	}
}

func (a *AccrualClient) CheckAccrual(ctx context.Context) {
	for {
		newOrders, err := a.repository.GetNewOrders(ctx)
		if err != nil {
			a.logger.Error(err.Error())
		}

		for _, order := range newOrders {
			a.orderCh <- order
		}

		select {
		case <-ctx.Done():
			a.logger.Info("finishing registration")
			return
		case <-time.After(RegistrationInterval):
			a.logger.Info("waiting for orders")
		}
	}
}

func (a *AccrualClient) GetAccrualStatus(
	ctx context.Context,
	orderNumber string,
) (domain.AccrualUpdate, error) {
	var accrualStatus domain.AccrualUpdate
	URI := a.address + "/" + orderNumber
	var resp *http.Response
	var err error

	for i := range MaxGetStatusAttempts {
		resp, err = a.sender.Get(URI)
		if err != nil {
			if i == MaxGetStatusAttempts-1 {
				return accrualStatus, err
			} else {
				continue
			}
		} else {
			break
		}
	}

	switch resp.StatusCode {
	case http.StatusNoContent | http.StatusInternalServerError:
		return accrualStatus, domain.ErrOrderNotRegisteredYet
	case http.StatusOK:
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			a.logger.Error(err.Error())
		}
		defer resp.Body.Close()

		err = json.Unmarshal(body, &accrualStatus)
		if err != nil {
			a.logger.Error(err.Error())
			return accrualStatus, domain.ErrIncorrectAccrualResponse
		}
		return accrualStatus, nil
	default:
		return accrualStatus, errors.New("unknown accrual system status")
	}

}

func (a *AccrualClient) Close() {
	close(a.orderCh)
}

// если 200 - взять статус и accrual, обновить статус и баланс (передать в канал)
// REGISTERED - обновить статус?, INVALID - обновить статус и null баланс
// PROCESSING проверить позже
//

// REGISTERED — заказ зарегистрирован, но вознаграждение не рассчитано;
// INVALID — заказ не принят к расчёту, и вознаграждение не будет начислено;
// PROCESSING — расчёт начисления в процессе;
// PROCESSED — расчёт начисления окончен;

// 429 — превышено количество запросов к сервису. - установить таймаут для всех запросов
// Формат ответа:

// 429 Too Many Requests HTTP/1.1
// Content-Type: text/plain
// Retry-After: 60

// No more than N requests per minute allowed
