package task

import (
	"log"
	"time"

	"gofood-takeout/internal/repository"
)

type OrderTask struct {
	orderRepo *repository.OrderRepo
}

func NewOrderTask(orderRepo *repository.OrderRepo) *OrderTask {
	return &OrderTask{orderRepo: orderRepo}
}

func (t *OrderTask) CancelTimeoutOrders() {
	threshold := time.Now().Add(-15 * time.Minute)
	result := t.orderRepo.CancelTimeoutOrders(threshold)
	if result > 0 {
		log.Printf("[OrderTask] cancelled %d timeout orders (before %s)", result, threshold.Format("2006-01-02 15:04:05"))
	}
}
