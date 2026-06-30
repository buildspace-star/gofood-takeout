package service

import (
	"fmt"
	"strings"
	"time"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"
)

type ReportService struct {
	orderRepo *repository.OrderRepo
	userRepo  *repository.UserRepo
}

func NewReportService(orderRepo *repository.OrderRepo, userRepo *repository.UserRepo) *ReportService {
	return &ReportService{orderRepo: orderRepo, userRepo: userRepo}
}

func (s *ReportService) TurnoverStatistics(begin, end string) (*model.TurnoverReportVO, error) {
	dates := generateDateList(begin, end)
	var turnovers []string
	for _, d := range dates {
		t, _ := s.orderRepo.SumTurnover(d+" 00:00:00", d+" 23:59:59")
		turnovers = append(turnovers, fmt.Sprintf("%.2f", t))
	}
	return &model.TurnoverReportVO{
		DateList:     strings.Join(dates, ","),
		TurnoverList: strings.Join(turnovers, ","),
	}, nil
}

func (s *ReportService) UserStatistics(begin, end string) (*model.UserReportVO, error) {
	dates := generateDateList(begin, end)
	var newUsers, totalUsers []string
	totalBefore, _ := s.userRepo.CountByCreateTime("", begin+" 00:00:00")
	for _, d := range dates {
		n, _ := s.userRepo.CountByCreateTime(d+" 00:00:00", d+" 23:59:59")
		newUsers = append(newUsers, fmt.Sprintf("%d", n))
		totalBefore += n
		totalUsers = append(totalUsers, fmt.Sprintf("%d", totalBefore))
	}
	return &model.UserReportVO{
		DateList:      strings.Join(dates, ","),
		NewUserList:   strings.Join(newUsers, ","),
		TotalUserList: strings.Join(totalUsers, ","),
	}, nil
}

func (s *ReportService) OrdersStatistics(begin, end string) (*model.OrderReportVO, error) {
	dates := generateDateList(begin, end)
	var orderCounts, turnovers []string
	var totalOrder, validOrder int64
	for _, d := range dates {
		tc, _ := s.orderRepo.CountOrders(d+" 00:00:00", d+" 23:59:59", []int{1, 2, 3, 4, 5, 6})
		vc, _ := s.orderRepo.CountOrders(d+" 00:00:00", d+" 23:59:59", []int{4, 5})
		t, _ := s.orderRepo.SumTurnover(d+" 00:00:00", d+" 23:59:59")
		orderCounts = append(orderCounts, fmt.Sprintf("%d", tc))
		turnovers = append(turnovers, fmt.Sprintf("%.2f", t))
		totalOrder += tc
		validOrder += vc
	}
	var rate float64
	if totalOrder > 0 {
		rate = float64(validOrder) / float64(totalOrder)
	}
	return &model.OrderReportVO{
		DateList:            strings.Join(dates, ","),
		OrderCountList:      strings.Join(orderCounts, ","),
		TurnoverList:        strings.Join(turnovers, ","),
		ValidOrderCount:     int(validOrder),
		OrderCompletionRate: rate,
		TotalOrderCount:     int(totalOrder),
	}, nil
}

func (s *ReportService) Top10(begin, end string) (*model.SalesTop10ReportVO, error) {
	list, err := s.orderRepo.Top10Sales(begin+" 00:00:00", end+" 23:59:59")
	if err != nil {
		return nil, err
	}
	var names, numbers []string
	for _, item := range list {
		names = append(names, item.Name)
		numbers = append(numbers, fmt.Sprintf("%d", item.Number))
	}
	return &model.SalesTop10ReportVO{
		NameList:   strings.Join(names, ","),
		NumberList: strings.Join(numbers, ","),
	}, nil
}

func generateDateList(begin, end string) []string {
	var dates []string
	start, _ := time.Parse("2006-01-02", begin)
	endTime, _ := time.Parse("2006-01-02", end)
	for !start.After(endTime) {
		dates = append(dates, start.Format("2006-01-02"))
		start = start.AddDate(0, 0, 1)
	}
	return dates
}
