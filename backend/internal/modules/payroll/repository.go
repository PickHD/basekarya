package payroll

import (
	"context"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/utils"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	CreateBulk(ctx context.Context, payroll *[]Payroll) error
	FindAll(ctx context.Context, filter *PayrollFilter) ([]Payroll, int64, error)
	FindByID(ctx context.Context, id uint) (*Payroll, error)
	GetExistingEmployeeID(ctx context.Context, month, year int) (map[uint]bool, error)
	UpdateStatus(ctx context.Context, id uint, status constants.PayrollStatus) error
	// FindDrafts returns the draft payrolls of a month, only for the company in ctx.
	FindDrafts(ctx context.Context, month, year int) ([]Payroll, error)
	// DeleteDrafts skips payrolls that are not a draft anymore, and returns how many it deleted.
	DeleteDrafts(ctx context.Context, ids []uint) (int64, error)
	FindTaxRecords(ctx context.Context, year int) ([]TaxRecord, error)
	FindTaxOpeningBalances(ctx context.Context, year int) ([]TaxOpeningBalance, error)
	SaveTaxOpeningBalance(ctx context.Context, balance *TaxOpeningBalance) error
	DeleteTaxOpeningBalance(ctx context.Context, employeeID uint, year int) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) CreateBulk(ctx context.Context, payroll *[]Payroll) error {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.CreateInBatches(payroll, 100).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *repository) FindAll(ctx context.Context, filter *PayrollFilter) ([]Payroll, int64, error) {
	var payrolls []Payroll
	var total int64

	query := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db).Model(&Payroll{})).
		Joins("JOIN employees ON employees.id = payrolls.employee_id").
		Preload("Employee")

	if filter.Month > 0 && filter.Year > 0 {
		startDate := time.Date(filter.Year, time.Month(filter.Month), 1, 0, 0, 0, 0, time.Local)
		endDate := startDate.AddDate(0, 1, -1)
		query = query.Where("period_date BETWEEN ? AND ? ", startDate, endDate)
	}

	if filter.Keyword != "" {
		keywordParam := "%" + filter.Keyword + "%"
		query = query.Where("LOWER(employees.full_name) LIKE LOWER(?) OR LOWER(employees.nik) LIKE LOWER(?)", keywordParam, keywordParam)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit
	err := query.
		Order("payrolls.created_at DESC").
		Limit(filter.Limit).
		Offset(offset).
		Find(&payrolls).Error

	return payrolls, total, err
}

func (r *repository) FindByID(ctx context.Context, id uint) (*Payroll, error) {
	var payroll Payroll
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	err := db.
		Preload("Employee").
		Preload("Details").
		First(&payroll, id).Error
	if err != nil {
		return nil, err
	}

	return &payroll, nil
}

func (r *repository) GetExistingEmployeeID(ctx context.Context, month, year int) (map[uint]bool, error) {
	var existingID []uint

	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, -1)

	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	err := db.Model(&Payroll{}).
		Where("period_date BETWEEN ? AND ?", startDate, endDate).
		Pluck("employee_id", &existingID).Error
	if err != nil {
		return nil, err
	}

	existingMap := make(map[uint]bool)
	for _, id := range existingID {
		existingMap[id] = true
	}

	return existingMap, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id uint, status constants.PayrollStatus) error {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	result := db.Model(&Payroll{}).
		Where("id = ? AND status <> ?", id, status).
		Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.Conflict("Payroll ini sudah dihapus atau sudah dibayar")
	}
	return nil
}

func (r *repository) FindDrafts(ctx context.Context, month, year int) ([]Payroll, error) {
	var drafts []Payroll
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	err := utils.GetDBFromContext(ctx, r.db).
		Preload("Employee").
		Where("company_id = ? AND status = ?", utils.GetCompanyIDFromCtx(ctx), constants.PayrollStatusDraft).
		Where("period_date BETWEEN ? AND ?", start, start.AddDate(0, 1, -1)).
		Find(&drafts).Error
	return drafts, err
}

func (r *repository) DeleteDrafts(ctx context.Context, ids []uint) (int64, error) {
	result := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db)).
		Where("id IN ? AND status = ?", ids, constants.PayrollStatusDraft).
		Delete(&Payroll{})
	return result.RowsAffected, result.Error
}

func (r *repository) FindTaxRecords(ctx context.Context, year int) ([]TaxRecord, error) {
	var records []TaxRecord
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.Local)
	err := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db).Model(&Payroll{})).
		Where("period_date BETWEEN ? AND ?", start, start.AddDate(1, 0, -1)).
		Order("period_date").
		Find(&records).Error
	return records, err
}

func (r *repository) FindTaxOpeningBalances(ctx context.Context, year int) ([]TaxOpeningBalance, error) {
	var balances []TaxOpeningBalance
	err := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db)).Where("year = ?", year).Find(&balances).Error
	return balances, err
}

func (r *repository) SaveTaxOpeningBalance(ctx context.Context, balance *TaxOpeningBalance) error {
	return utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db)).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "employee_id"}, {Name: "year"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"from_month", "until_month", "taxable_gross", "pension_contribution", "pph21_amount", "updated_at",
		}),
	}).Create(balance).Error
}

func (r *repository) DeleteTaxOpeningBalance(ctx context.Context, employeeID uint, year int) error {
	return utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db)).
		Where("employee_id = ? AND year = ?", employeeID, year).
		Delete(&TaxOpeningBalance{}).Error
}
