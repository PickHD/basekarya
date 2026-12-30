package seeder

import (
	"errors"
	"slices"
	"time"

	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/tax"

	"gorm.io/gorm"
)

func seedTaxAndBPJSData(tx *gorm.DB) error {
	if err := seedPTKPConfigs(tx); err != nil {
		return err
	}
	if err := seedTERBrackets(tx); err != nil {
		return err
	}
	if err := seedBPJSRateConfigs(tx); err != nil {
		return err
	}
	return nil
}

func seedPTKPConfigs(tx *gorm.DB) error {
	ptkpConfigs := []tax.PTKPConfig{
		{Code: "TK/0", AnnualAmount: 54000000, EffectiveYear: 2026},
		{Code: "TK/1", AnnualAmount: 58500000, EffectiveYear: 2026},
		{Code: "TK/2", AnnualAmount: 63000000, EffectiveYear: 2026},
		{Code: "TK/3", AnnualAmount: 67500000, EffectiveYear: 2026},
		{Code: "K/0", AnnualAmount: 58500000, EffectiveYear: 2026},
		{Code: "K/1", AnnualAmount: 63000000, EffectiveYear: 2026},
		{Code: "K/2", AnnualAmount: 67500000, EffectiveYear: 2026},
		{Code: "K/3", AnnualAmount: 72000000, EffectiveYear: 2026},
	}

	for _, p := range ptkpConfigs {
		var existing tax.PTKPConfig
		err := tx.Where("code = ? AND effective_year = ?", p.Code, p.EffectiveYear).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

// seedTERBrackets seeds the monthly effective rates from the annex of PP 58/2023.
// MinMonthlySalary is the exclusive lower bound of a bracket ("di atas Rp...").
func seedTERBrackets(tx *gorm.DB) error {
	efFrom := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	catA := []tax.TERBracket{
		{Category: "A", BracketNumber: 1, MinMonthlySalary: 0, Rate: 0.0, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 2, MinMonthlySalary: 5400000, Rate: 0.0025, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 3, MinMonthlySalary: 5650000, Rate: 0.0050, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 4, MinMonthlySalary: 5950000, Rate: 0.0075, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 5, MinMonthlySalary: 6300000, Rate: 0.0100, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 6, MinMonthlySalary: 6750000, Rate: 0.0125, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 7, MinMonthlySalary: 7500000, Rate: 0.0150, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 8, MinMonthlySalary: 8550000, Rate: 0.0175, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 9, MinMonthlySalary: 9650000, Rate: 0.0200, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 10, MinMonthlySalary: 10050000, Rate: 0.0225, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 11, MinMonthlySalary: 10350000, Rate: 0.0250, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 12, MinMonthlySalary: 10700000, Rate: 0.0300, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 13, MinMonthlySalary: 11050000, Rate: 0.0350, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 14, MinMonthlySalary: 11600000, Rate: 0.0400, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 15, MinMonthlySalary: 12500000, Rate: 0.0500, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 16, MinMonthlySalary: 13750000, Rate: 0.0600, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 17, MinMonthlySalary: 15100000, Rate: 0.0700, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 18, MinMonthlySalary: 16950000, Rate: 0.0800, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 19, MinMonthlySalary: 19750000, Rate: 0.0900, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 20, MinMonthlySalary: 24150000, Rate: 0.1000, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 21, MinMonthlySalary: 26450000, Rate: 0.1100, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 22, MinMonthlySalary: 28000000, Rate: 0.1200, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 23, MinMonthlySalary: 30050000, Rate: 0.1300, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 24, MinMonthlySalary: 32400000, Rate: 0.1400, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 25, MinMonthlySalary: 35400000, Rate: 0.1500, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 26, MinMonthlySalary: 39100000, Rate: 0.1600, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 27, MinMonthlySalary: 43850000, Rate: 0.1700, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 28, MinMonthlySalary: 47800000, Rate: 0.1800, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 29, MinMonthlySalary: 51400000, Rate: 0.1900, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 30, MinMonthlySalary: 56300000, Rate: 0.2000, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 31, MinMonthlySalary: 62200000, Rate: 0.2100, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 32, MinMonthlySalary: 68600000, Rate: 0.2200, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 33, MinMonthlySalary: 77500000, Rate: 0.2300, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 34, MinMonthlySalary: 89000000, Rate: 0.2400, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 35, MinMonthlySalary: 103000000, Rate: 0.2500, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 36, MinMonthlySalary: 125000000, Rate: 0.2600, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 37, MinMonthlySalary: 157000000, Rate: 0.2700, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 38, MinMonthlySalary: 206000000, Rate: 0.2800, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 39, MinMonthlySalary: 337000000, Rate: 0.2900, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 40, MinMonthlySalary: 454000000, Rate: 0.3000, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 41, MinMonthlySalary: 550000000, Rate: 0.3100, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 42, MinMonthlySalary: 695000000, Rate: 0.3200, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 43, MinMonthlySalary: 910000000, Rate: 0.3300, EffectiveFrom: efFrom},
		{Category: "A", BracketNumber: 44, MinMonthlySalary: 1400000000, Rate: 0.3400, EffectiveFrom: efFrom},
	}

	catB := []tax.TERBracket{
		{Category: "B", BracketNumber: 1, MinMonthlySalary: 0, Rate: 0.0, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 2, MinMonthlySalary: 6200000, Rate: 0.0025, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 3, MinMonthlySalary: 6500000, Rate: 0.0050, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 4, MinMonthlySalary: 6850000, Rate: 0.0075, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 5, MinMonthlySalary: 7300000, Rate: 0.0100, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 6, MinMonthlySalary: 9200000, Rate: 0.0150, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 7, MinMonthlySalary: 10750000, Rate: 0.0200, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 8, MinMonthlySalary: 11250000, Rate: 0.0250, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 9, MinMonthlySalary: 11600000, Rate: 0.0300, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 10, MinMonthlySalary: 12600000, Rate: 0.0400, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 11, MinMonthlySalary: 13600000, Rate: 0.0500, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 12, MinMonthlySalary: 14950000, Rate: 0.0600, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 13, MinMonthlySalary: 16400000, Rate: 0.0700, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 14, MinMonthlySalary: 18450000, Rate: 0.0800, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 15, MinMonthlySalary: 21850000, Rate: 0.0900, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 16, MinMonthlySalary: 26000000, Rate: 0.1000, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 17, MinMonthlySalary: 27700000, Rate: 0.1100, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 18, MinMonthlySalary: 29350000, Rate: 0.1200, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 19, MinMonthlySalary: 31450000, Rate: 0.1300, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 20, MinMonthlySalary: 33950000, Rate: 0.1400, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 21, MinMonthlySalary: 37100000, Rate: 0.1500, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 22, MinMonthlySalary: 41100000, Rate: 0.1600, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 23, MinMonthlySalary: 45800000, Rate: 0.1700, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 24, MinMonthlySalary: 49500000, Rate: 0.1800, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 25, MinMonthlySalary: 53800000, Rate: 0.1900, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 26, MinMonthlySalary: 58500000, Rate: 0.2000, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 27, MinMonthlySalary: 64000000, Rate: 0.2100, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 28, MinMonthlySalary: 71000000, Rate: 0.2200, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 29, MinMonthlySalary: 80000000, Rate: 0.2300, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 30, MinMonthlySalary: 93000000, Rate: 0.2400, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 31, MinMonthlySalary: 109000000, Rate: 0.2500, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 32, MinMonthlySalary: 129000000, Rate: 0.2600, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 33, MinMonthlySalary: 163000000, Rate: 0.2700, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 34, MinMonthlySalary: 211000000, Rate: 0.2800, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 35, MinMonthlySalary: 374000000, Rate: 0.2900, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 36, MinMonthlySalary: 459000000, Rate: 0.3000, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 37, MinMonthlySalary: 555000000, Rate: 0.3100, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 38, MinMonthlySalary: 704000000, Rate: 0.3200, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 39, MinMonthlySalary: 957000000, Rate: 0.3300, EffectiveFrom: efFrom},
		{Category: "B", BracketNumber: 40, MinMonthlySalary: 1405000000, Rate: 0.3400, EffectiveFrom: efFrom},
	}

	catC := []tax.TERBracket{
		{Category: "C", BracketNumber: 1, MinMonthlySalary: 0, Rate: 0.0, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 2, MinMonthlySalary: 6600000, Rate: 0.0025, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 3, MinMonthlySalary: 6950000, Rate: 0.0050, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 4, MinMonthlySalary: 7350000, Rate: 0.0075, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 5, MinMonthlySalary: 7800000, Rate: 0.0100, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 6, MinMonthlySalary: 8850000, Rate: 0.0125, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 7, MinMonthlySalary: 9800000, Rate: 0.0150, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 8, MinMonthlySalary: 10950000, Rate: 0.0175, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 9, MinMonthlySalary: 11200000, Rate: 0.0200, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 10, MinMonthlySalary: 12050000, Rate: 0.0300, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 11, MinMonthlySalary: 12950000, Rate: 0.0400, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 12, MinMonthlySalary: 14150000, Rate: 0.0500, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 13, MinMonthlySalary: 15550000, Rate: 0.0600, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 14, MinMonthlySalary: 17050000, Rate: 0.0700, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 15, MinMonthlySalary: 19500000, Rate: 0.0800, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 16, MinMonthlySalary: 22700000, Rate: 0.0900, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 17, MinMonthlySalary: 26600000, Rate: 0.1000, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 18, MinMonthlySalary: 28100000, Rate: 0.1100, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 19, MinMonthlySalary: 30100000, Rate: 0.1200, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 20, MinMonthlySalary: 32600000, Rate: 0.1300, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 21, MinMonthlySalary: 35400000, Rate: 0.1400, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 22, MinMonthlySalary: 38900000, Rate: 0.1500, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 23, MinMonthlySalary: 43000000, Rate: 0.1600, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 24, MinMonthlySalary: 47400000, Rate: 0.1700, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 25, MinMonthlySalary: 51200000, Rate: 0.1800, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 26, MinMonthlySalary: 55800000, Rate: 0.1900, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 27, MinMonthlySalary: 60400000, Rate: 0.2000, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 28, MinMonthlySalary: 66700000, Rate: 0.2100, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 29, MinMonthlySalary: 74500000, Rate: 0.2200, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 30, MinMonthlySalary: 83200000, Rate: 0.2300, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 31, MinMonthlySalary: 95600000, Rate: 0.2400, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 32, MinMonthlySalary: 110000000, Rate: 0.2500, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 33, MinMonthlySalary: 134000000, Rate: 0.2600, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 34, MinMonthlySalary: 169000000, Rate: 0.2700, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 35, MinMonthlySalary: 221000000, Rate: 0.2800, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 36, MinMonthlySalary: 390000000, Rate: 0.2900, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 37, MinMonthlySalary: 463000000, Rate: 0.3000, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 38, MinMonthlySalary: 561000000, Rate: 0.3100, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 39, MinMonthlySalary: 709000000, Rate: 0.3200, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 40, MinMonthlySalary: 965000000, Rate: 0.3300, EffectiveFrom: efFrom},
		{Category: "C", BracketNumber: 41, MinMonthlySalary: 1419000000, Rate: 0.3400, EffectiveFrom: efFrom},
	}

	for _, b := range slices.Concat(catA, catB, catC) {
		var existing tax.TERBracket
		err := tx.Where("category = ? AND bracket_number = ? AND company_id IS NULL", b.Category, b.BracketNumber).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := tx.Create(&b).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if seededWithOldDate(existing, b) {
			if err := tx.Model(&existing).Update("effective_from", b.EffectiveFrom).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// seededWithOldDate reports whether existing is an unedited row from an earlier
// version of this seed, which dated the rates from 2026 instead of 2024.
func seededWithOldDate(existing, seed tax.TERBracket) bool {
	return existing.EffectiveFrom.Format(time.DateOnly) == "2026-01-01" &&
		existing.MinMonthlySalary == seed.MinMonthlySalary &&
		existing.Rate == seed.Rate
}

// seedBPJSRateConfigs seeds the BPJS contribution rates. The JP wage cap rises every
// March; add the new cap here once BPJS Ketenagakerjaan announces it.
func seedBPJSRateConfigs(tx *gorm.DB) error {
	if err := upgradeOldBPJSSeed(tx); err != nil {
		return err
	}

	efFrom := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	kesehatanCap := 12000000.0

	configs := []bpjs.BPJSRateConfig{
		{Type: "KESEHATAN", EmployeeRate: 0.0100, EmployerRate: 0.0400, MaxSalaryCap: &kesehatanCap, IsActive: true, EffectiveFrom: efFrom},
		{Type: "JHT", EmployeeRate: 0.0200, EmployerRate: 0.0370, IsActive: true, EffectiveFrom: efFrom},
		{Type: "JKK", EmployeeRate: 0.0000, EmployerRate: 0.0054, IsActive: true, EffectiveFrom: efFrom},
		{Type: "JKM", EmployeeRate: 0.0000, EmployerRate: 0.0030, IsActive: true, EffectiveFrom: efFrom},
	}

	jpCaps := []struct {
		from time.Time
		cap  float64
	}{
		{efFrom, 9559600}, // set in March 2023
		{time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC), 10042300},
		{time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC), 10547400},
		{time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), 11086300},
	}
	for i, c := range jpCaps {
		config := bpjs.BPJSRateConfig{Type: "JP", EmployeeRate: 0.0100, EmployerRate: 0.0200, MaxSalaryCap: &c.cap, IsActive: true, EffectiveFrom: c.from}
		if i+1 < len(jpCaps) {
			until := jpCaps[i+1].from.AddDate(0, 0, -1)
			config.EffectiveUntil = &until
		}
		configs = append(configs, config)
	}

	for _, c := range configs {
		var existing bpjs.BPJSRateConfig
		err := tx.Where("type = ? AND company_id IS NULL AND DATE(effective_from) = ?", c.Type, c.EffectiveFrom.Format(time.DateOnly)).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := tx.Create(&c).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			if err := tx.Model(&existing).Updates(map[string]interface{}{
				"employee_rate": c.EmployeeRate,
				"employer_rate": c.EmployerRate,
				"is_active":     c.IsActive,
			}).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// upgradeOldBPJSSeed converts rows from an earlier version of this seed, which dated the
// rates from 2026 and had a single JP row without a wage cap.
func upgradeOldBPJSSeed(tx *gorm.DB) error {
	old := func() *gorm.DB {
		return tx.Model(&bpjs.BPJSRateConfig{}).Where("company_id IS NULL AND DATE(effective_from) = ?", "2026-01-01")
	}
	if err := old().Where("type = ? AND max_salary_cap IS NULL", "JP").Delete(&bpjs.BPJSRateConfig{}).Error; err != nil {
		return err
	}
	return old().Where("type IN ?", []string{"KESEHATAN", "JHT", "JKK", "JKM"}).
		Update("effective_from", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)).Error
}
