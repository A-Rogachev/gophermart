package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
)

const (
	RegisterOrderBufferSize int           = 100
	UpdatersPoolSize                      = 3
	RegistrationInterval    time.Duration = 5 * time.Second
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

type AccrualRateLimiter interface {
	ParseRetryAfter(string) time.Duration
	Pause(time.Duration)
	Wait(context.Context) error
}

type AccrualClient struct {
	sender     *http.Client
	address    string
	orderCh    chan string
	repository AccrualRepository
	logger     ports.Logger
	limiter    AccrualRateLimiter
}

func NewAccrualClient(
	accrualURI string,
	repository AccrualRepository,
	httpClient *http.Client,
	logger ports.Logger,
) (*AccrualClient, error) {
	address, err := url.JoinPath(accrualURI, "api/orders/")
	if err != nil {
		return nil, fmt.Errorf("update order: %w", err)
	}
	return &AccrualClient{
		sender:     httpClient,
		address:    address,
		orderCh:    make(chan string, RegisterOrderBufferSize),
		repository: repository,
		logger:     logger,
		limiter:    NewRateLimiter(),
	}, nil
}

func (a *AccrualClient) Stop() {
	close(a.orderCh)
}

func (a *AccrualClient) Run(ctx context.Context) {
	go a.CheckAccrual(ctx)
	go a.DoUpdates(ctx)
}

func (a *AccrualClient) DoUpdates(ctx context.Context) {
	var updaters sync.WaitGroup
	for i := range UpdatersPoolSize {
		updaters.Add(1)
		go func() {
			defer updaters.Done()
			a.updateAccrual(ctx, a.orderCh, i)
		}()
	}
	go func() {
		updaters.Wait()
	}()
}

func (a *AccrualClient) updateAccrual(ctx context.Context, ch chan string, workerID int) {
	for {
		select {
		case orderNumber, ok := <-ch:
			if !ok {
				return
			}
			accrualStatus, err := a.GetAccrualStatus(ctx, orderNumber)
			if err != nil {
				if errors.Is(err, domain.ErrOrderNotRegisteredYet) {
					a.logger.Error(err.Error())
				}
			} else {
				err = a.repository.UpdateAccrual(ctx, accrualStatus)
				if err != nil {
					a.logger.Error(err.Error())
				}
			}
		case <-ctx.Done():
			a.logger.Info(fmt.Sprintf("accrual checker -> worker %d finished", workerID))
			return
		}
	}
}

func (a *AccrualClient) CheckAccrual(ctx context.Context) {
	ticker := time.NewTicker(RegistrationInterval)
	defer ticker.Stop()

	for {
		newOrders, err := a.repository.GetNewOrders(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			a.logger.Error(err.Error())
		} else {
			for _, order := range newOrders {
				select {
				case a.orderCh <- order:
				case <-ctx.Done():
					a.logger.Info("accrual checker -> finishing sending orders")
					return
				}
			}
		}

		select {
		case <-ctx.Done():
			a.logger.Info("accrual checker -> finishing checking orders")
			return
		case <-ticker.C:
			a.logger.Debug("waiting for orders to process")
		}
	}
}

func (a *AccrualClient) GetAccrualStatus(
	ctx context.Context,
	orderNumber string,
) (domain.AccrualUpdate, error) {
	var accrualStatus domain.AccrualUpdate
	URI := a.address + orderNumber
	var resp *http.Response
	var err error

	for i := range MaxGetStatusAttempts {
		if err := a.limiter.Wait(ctx); err != nil {
			return accrualStatus, err
		}
		req, _ := http.NewRequestWithContext(
			ctx,
			"GET",
			URI,
			bytes.NewBuffer([]byte("something")),
		)
		resp, err = a.sender.Do(req)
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
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusInternalServerError:
		return accrualStatus, domain.ErrOrderNotRegisteredYet
	case http.StatusTooManyRequests:
		retryAfter := a.limiter.ParseRetryAfter(resp.Header.Get("Retry-After"))
		a.limiter.Pause(retryAfter)
		return accrualStatus, fmt.Errorf("accrual rate limit: retry after %s", retryAfter)
	case http.StatusOK:
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			a.logger.Error(err.Error())
			return accrualStatus, err
		}
		err = json.Unmarshal(body, &accrualStatus)
		if err != nil {
			a.logger.Error(err.Error())
			return accrualStatus, domain.ErrIncorrectAccrualResponse
		}
		if accrualStatus.Status == "REGISTERED" {
			accrualStatus.Status = string(domain.OrderStatusNew)
		}
		return accrualStatus, nil
	default:
		return accrualStatus, errors.New("unknown accrual system status")
	}

}
