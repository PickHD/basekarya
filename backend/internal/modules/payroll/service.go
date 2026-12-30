package payroll

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/logger"
	"basekarya-backend/pkg/response"
	"basekarya-backend/pkg/utils"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/signintech/gopdf"
	"gorm.io/gorm"
)

type Service interface {
	GenerateAll(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error)
	GetList(ctx context.Context, filter *PayrollFilter) ([]PayrollListResponse, *response.Meta, error)
	GetDetail(ctx context.Context, id uint) (*PayrollDetailResponse, error)
	// GeneratePayslipPDF finds only payslips of ownerID, unless it is 0.
	GeneratePayslipPDF(ctx context.Context, id, ownerID uint) (*gopdf.GoPdf, *Payroll, error)
	MarkAsPaid(ctx context.Context, id uint) error
	DeleteDraft(ctx context.Context, id uint) error
	DeleteDrafts(ctx context.Context, req *DeleteDraftsRequest) (*DeleteDraftsResponse, error)
	BlastPayslipEmail(ctx context.Context, id uint) error
	ListTaxOpeningBalances(ctx context.Context, year int) ([]TaxOpeningBalanceResponse, error)
	SaveTaxOpeningBalance(ctx context.Context, req *TaxOpeningBalanceRequest) error
	DeleteTaxOpeningBalance(ctx context.Context, employeeID uint, year int) error
}

type service struct {
	repo               Repository
	user               UserProvider
	reimbursement      ReimbursementProvider
	attendance         AttendanceProvider
	company            CompanyProvider
	notification       NotificationProvider
	transactionManager infrastructure.TransactionManager
	client             *http.Client
	email              EmailProvider
	loan               LoanProvider
	overtime           OvertimeProvider
	taxProv            TaxProvider
	bpjsProv           BPJSProvider
}

func NewService(repo Repository,
	user UserProvider,
	reimbursement ReimbursementProvider,
	attendance AttendanceProvider,
	company CompanyProvider,
	notification NotificationProvider,
	transactionManager infrastructure.TransactionManager,
	client *http.Client,
	email EmailProvider,
	loan LoanProvider,
	overtime OvertimeProvider,
	taxProv TaxProvider,
	bpjsProv BPJSProvider,
) Service {
	return &service{repo, user, reimbursement, attendance, company, notification, transactionManager, client, email, loan, overtime, taxProv, bpjsProv}
}

func (s *service) GenerateAll(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	employees, err := s.user.FindAllEmployeeActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch all employee active: %w", err)
	}

	employeeIds := make([]uint, len(employees))
	for i, emp := range employees {
		employeeIds[i] = emp.ID
	}

	existingPayrollMap, err := s.repo.GetExistingEmployeeID(ctx, req.Month, req.Year)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch existing employee id: %w", err)
	}

	attendanceMap, err := s.attendance.GetBulkLateDuration(ctx, req.Month, req.Year)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bulk late duration: %w", err)
	}

	reimburseMap, err := s.reimbursement.GetBulkApprovedAmount(ctx, req.Month, req.Year)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bulk approved amount: %w", err)
	}

	loanMap, err := s.loan.GetBulkActiveLoansByEmployeeIds(ctx, employeeIds)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bulk active loans by employee ids: %w", err)
	}

	overtimeMap, err := s.overtime.GetBulkActiveOvertimesByEmployeeIds(ctx, req.Month, req.Year, employeeIds)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bulk overtime amounts: %w", err)
	}

	var successCount int
	periodDate := time.Date(req.Year, time.Month(req.Month), 1, 0, 0, 0, 0, time.Local)

	// PPh 21 and BPJS use the rates in force on the last day of the payroll period
	rateDate := periodDate.AddDate(0, 1, -1)

	var taxYears map[uint]taxYear
	if s.taxProv != nil {
		if taxYears, err = s.findTaxYears(ctx, req.Year); err != nil {
			return nil, err
		}
	}

	var payrollsToInsert []Payroll
	var incomplete []IncompleteTaxYear
	warnings := []string{}

	for _, emp := range employees {
		// if already exist on this year & month, skip
		if existingPayrollMap[emp.ID] {
			continue
		}

		year := taxYears[emp.ID]
		alreadyLeft, leavesThisMonth := employmentEnd(emp, periodDate)
		if alreadyLeft {
			last := emp.LastWorkingDate
			if len(year.payrolls) > 0 && last.Year() == req.Year && !year.settledFrom(int(last.Month())) {
				warnings = append(warnings, fmt.Sprintf("%s left in %s, but PPh 21 was not settled in that month's payroll",
					emp.FullName, monthName(req.Year, int(last.Month()))))
			}
			continue
		}
		worked, daysInMonth := workedDays(emp, periodDate)
		if worked == 0 {
			// not started yet
			continue
		}
		if year.settledFrom(req.Month) {
			warnings = append(warnings, fmt.Sprintf("%s was skipped for %s, because PPh 21 was already settled in a later month",
				emp.FullName, monthName(req.Year, req.Month)))
			continue
		}
		if year.coveredByOpeningBalance(req.Month) {
			return nil, fmt.Errorf("%w: the opening balance of %s already covers %s",
				ErrInvalidTaxData, emp.FullName, monthName(req.Year, req.Month))
		}

		// the last tax month of the year settles the tax of the whole year
		settlesTax := s.taxProv != nil && (req.Month == int(time.December) || leavesThisMonth)
		if settlesTax && !req.AllowIncompleteYear {
			if missing := year.missingMonths(firstMonth(emp, req.Year), req.Month); len(missing) > 0 {
				incomplete = append(incomplete, IncompleteTaxYear{
					EmployeeID: emp.ID, EmployeeName: emp.FullName, EmployeeNIK: emp.NIK, MissingMonths: missing,
				})
				continue
			}
		}

		// take data with O(1) lookup
		// a partial month prorates the pay, but not the overtime rate or the BPJS wage base
		baseSalary := prorate(emp.BaseSalary, worked, daysInMonth)
		totalLateMinutes := attendanceMap[emp.ID]
		reimburseAmount := reimburseMap[emp.UserID]

		// calculate loan
		loanData := loanMap[emp.ID]
		loanAmount := loanData.InstallmentAmount
		loanData.RemainingAmount -= loanAmount

		// calculate overtime nominal
		// hourly wage = 1/173 * base salary
		hourlyWage := emp.BaseSalary / 173
		totalOvertimeMinutes := overtimeMap[emp.ID]
		overtimeAmount := 0.0

		if totalOvertimeMinutes > 0 {
			overtimeHours := float64(totalOvertimeMinutes) / 60.0

			// simplified rule: 1.5x for first hour, 2.0x for the rest
			if overtimeHours <= 1.0 {
				overtimeAmount = overtimeHours * 1.5 * hourlyWage
			} else {
				// first hour is 1.5x, remaining hours are 2.0x
				overtimeAmount = (1.0 * 1.5 * hourlyWage) + ((overtimeHours - 1.0) * 2.0 * hourlyWage)
			}
		}

		// Calculate BPJS contributions
		var bpjsEmployeeTotal float64
		var bpjsComponents []bpjs.BPJSComponent
		if s.bpjsProv != nil {
			bpjsComponents, err = s.bpjsProv.CalculateAll(ctx, emp.BaseSalary, rateDate)
			if err != nil {
				return nil, fmt.Errorf("failed to calculate BPJS for employee %s: %w", emp.FullName, err)
			}
		}

		// reimbursements repay the employee's expenses, so they are not income
		taxableGross := baseSalary + overtimeAmount
		var pensionContribution float64
		for _, c := range bpjsComponents {
			if !c.IsEmployerBorne {
				bpjsEmployeeTotal += c.EmployeeAmount
			}
			taxableGross += c.TaxableAmount()
			pensionContribution += c.PensionContribution()
		}

		// Calculate PPh 21, negative when overpaid tax is returned to the employee
		var pph21Amount float64
		if settlesTax {
			paid := year.totals()
			result, err := s.taxProv.CalculateAnnual(ctx, tax.AnnualTaxInput{
				Year:                req.Year,
				PTKPCode:            tax.PTKPCode(emp.MaritalStatus, emp.DependentsCount),
				Months:              paid.months + 1,
				Gross:               paid.gross + taxableGross,
				PensionContribution: paid.pensionContribution + pensionContribution,
				TaxPaid:             paid.taxPaid,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to settle PPh 21 for employee %s: %w", emp.FullName, err)
			}
			pph21Amount = result.TaxDue
		} else if s.taxProv != nil {
			result, err := s.taxProv.CalculateTER(ctx, taxableGross, emp.MaritalStatus, emp.DependentsCount, rateDate)
			if err != nil {
				return nil, fmt.Errorf("failed to calculate PPh 21 for employee %s: %w", emp.FullName, err)
			}
			pph21Amount = result.MonthlyPPh21
		}

		// calculate net salary
		latePenaltyAmount := float64(totalLateMinutes * constants.PenaltyPerMinuteLate)
		taxDeduction, taxRefund := max(pph21Amount, 0), max(-pph21Amount, 0)
		totalAllowance := baseSalary + reimburseAmount + overtimeAmount + taxRefund
		totalDeduction := latePenaltyAmount + loanAmount + taxDeduction + bpjsEmployeeTotal
		netSalary := totalAllowance - totalDeduction
		if netSalary < 0 {
			warnings = append(warnings, fmt.Sprintf("%s has a negative net salary for %s, because the deductions exceed the pay",
				emp.FullName, monthName(req.Year, req.Month)))
		}

		// construct object
		companyID := utils.GetCompanyIDFromCtx(ctx)

		payroll := Payroll{
			CompanyID:      companyID,
			EmployeeID:     emp.ID,
			PeriodDate:     periodDate,
			BaseSalary:     baseSalary,
			TotalAllowance: totalAllowance,
			TotalDeduction: totalDeduction,
			NetSalary:      netSalary,

			TaxableGross:        taxableGross,
			PensionContribution: pensionContribution,
			PPh21Amount:         pph21Amount,
			IsTaxSettlement:     settlesTax,

			Status:  constants.PayrollStatusDraft,
			Details: []PayrollDetail{},
		}

		baseSalaryTitle := "Base Salary"
		if worked < daysInMonth {
			baseSalaryTitle = fmt.Sprintf("Base Salary (%d/%d hari)", worked, daysInMonth)
		}
		payroll.Details = append(payroll.Details, PayrollDetail{
			CompanyID: companyID,
			Title:     baseSalaryTitle,
			Type:      constants.DetailTypeAllowance,
			Amount:    baseSalary,
		})

		// check if reimburse amount not zero
		if reimburseAmount > 0 {
			payroll.Details = append(payroll.Details, PayrollDetail{
				CompanyID: companyID,
				Title:     "Reimbursement",
				Type:      constants.DetailTypeAllowance,
				Amount:    reimburseAmount,
			})
		}

		if overtimeAmount > 0 {
			payroll.Details = append(payroll.Details, PayrollDetail{
				CompanyID: companyID,
				Title:     fmt.Sprintf("Uang Lembur (%d jam %d menit)", totalOvertimeMinutes/60, totalOvertimeMinutes%60),
				Type:      constants.DetailTypeAllowance,
				Amount:    overtimeAmount,
			})
		}

		if latePenaltyAmount > 0 {
			payroll.Details = append(payroll.Details, PayrollDetail{
				CompanyID: companyID,
				Title:     fmt.Sprintf("Potongan Terlambat (%d menit)", totalLateMinutes),
				Type:      constants.DetailTypeDeduction,
				Amount:    latePenaltyAmount,
			})
		}

		if loanAmount > 0 {
			payroll.Details = append(payroll.Details, PayrollDetail{
				CompanyID: companyID,
				Title:     "Potongan Kasbon",
				Type:      constants.DetailTypeDeduction,
				Amount:    loanAmount,
			})
		}

		// BPJS employee deductions
		for _, c := range bpjsComponents {
			if !c.IsEmployerBorne && c.EmployeeAmount > 0 {
				code := c.Code
				group := "BPJS"
				payroll.Details = append(payroll.Details, PayrollDetail{
					CompanyID: companyID,
					Title:     "BPJS " + c.Type,
					Type:      constants.DetailTypeDeduction,
					Amount:    c.EmployeeAmount,
					Code:      &code,
					Group:     &group,
				})
			}
		}

		// PPh 21
		if taxDeduction > 0 {
			code := "PPH21"
			group := "TAX"
			title := "PPh 21"
			if settlesTax {
				title = "PPh 21 (Perhitungan Tahunan)"
			}
			payroll.Details = append(payroll.Details, PayrollDetail{
				CompanyID: companyID,
				Title:     title,
				Type:      constants.DetailTypeDeduction,
				Amount:    taxDeduction,
				Code:      &code,
				Group:     &group,
			})
		}
		if taxRefund > 0 {
			code := "PPH21_REFUND"
			group := "TAX"
			payroll.Details = append(payroll.Details, PayrollDetail{
				CompanyID: companyID,
				Title:     "Pengembalian PPh 21",
				Type:      constants.DetailTypeAllowance,
				Amount:    taxRefund,
				Code:      &code,
				Group:     &group,
			})
		}

		// BPJS employer contributions
		for _, c := range bpjsComponents {
			if c.IsEmployerBorne && c.EmployerAmount > 0 {
				code := c.Code
				group := "BPJS"
				payroll.Details = append(payroll.Details, PayrollDetail{
					CompanyID:       companyID,
					Title:           "BPJS " + c.Type + " (Employer)",
					Type:            constants.DetailTypeAllowance,
					Amount:          c.EmployerAmount,
					Code:            &code,
					Group:           &group,
					IsEmployerBorne: true,
				})
			}
		}

		// insert to slice & update success count
		payrollsToInsert = append(payrollsToInsert, payroll)
		successCount++
	}

	if len(incomplete) > 0 {
		return nil, &IncompleteTaxYearError{Employees: incomplete}
	}

	// check if payrollsToInsert empty, return 0
	if len(payrollsToInsert) == 0 && len(warnings) == 0 {
		return nil, nil
	}

	// bulk insert payrolls
	if len(payrollsToInsert) > 0 {
		if err := s.repo.CreateBulk(ctx, &payrollsToInsert); err != nil {
			logger.Errorf("Failed create bulk payrolls %w", err)

			return nil, err
		}
	}

	return &GenerateResponse{
		SuccessCount: successCount,
		Year:         req.Year,
		Month:        req.Month,
		Warnings:     warnings,
	}, nil
}

func (s *service) GetList(ctx context.Context, filter *PayrollFilter) ([]PayrollListResponse, *response.Meta, error) {
	data, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, nil, err
	}

	if len(data) == 0 {
		return []PayrollListResponse{}, nil, nil
	}

	var responses []PayrollListResponse
	for _, p := range data {
		empName := "Unknown"
		empNIK := "-"
		if p.Employee != nil {
			empName = p.Employee.FullName
			empNIK = p.Employee.NIK
		}

		responses = append(responses, PayrollListResponse{
			ID:           p.ID,
			EmployeeName: empName,
			EmployeeNIK:  empNIK,
			PeriodDate:   p.PeriodDate.Format(constants.DefaultTimeFormat),
			NetSalary:    p.NetSalary,
			Status:       string(p.Status),
			CreatedAt:    p.CreatedAt,
		})
	}

	meta := response.NewMetaOffset(filter.Page, filter.Limit, total)
	return responses, meta, nil
}

func (s *service) GetDetail(ctx context.Context, id uint) (*PayrollDetailResponse, error) {
	payroll, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if payroll.Employee == nil {
		return nil, errors.New("employee not found")
	}

	emp := payroll.Employee

	details := make([]Detail, 0, len(payroll.Details))
	for _, detail := range payroll.Details {
		details = append(details, Detail{
			ID:        detail.ID,
			PayrollID: detail.PayrollID,
			Title:     detail.Title,
			Type:      detail.Type,
			Amount:    detail.Amount,

			IsEmployerBorne: detail.IsEmployerBorne,
		})
	}

	payrollDetail := PayrollDetailResponse{
		ID:                        payroll.ID,
		EmployeeID:                emp.ID,
		EmployeeName:              emp.FullName,
		EmployeeNIK:               emp.NIK,
		EmployeeBankNumber:        emp.BankAccountNumber,
		EmployeeBankName:          emp.BankName,
		EmployeeBankAccountHolder: emp.BankAccountHolder,
		PeriodDate:                payroll.PeriodDate.Format(constants.DefaultTimeFormat),
		BaseSalary:                payroll.BaseSalary,
		TotalAllowance:            payroll.TotalAllowance,
		TotalDeduction:            payroll.TotalDeduction,
		NetSalary:                 payroll.NetSalary,
		Status:                    string(payroll.Status),
		CreatedAt:                 payroll.CreatedAt,
		Details:                   details,
	}

	return &payrollDetail, nil
}

func (s *service) GeneratePayslipPDF(ctx context.Context, id, ownerID uint) (*gopdf.GoPdf, *Payroll, error) {
	payroll, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if ownerID != 0 && (payroll.Employee == nil || payroll.Employee.UserID != ownerID) {
		return nil, nil, gorm.ErrRecordNotFound
	}

	company, err := s.company.FindByID(ctx, payroll.CompanyID)
	if err != nil {
		return nil, nil, err
	}

	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddPage()

	// Pastikan warna teks default hitam
	pdf.SetTextColor(0, 0, 0)

	// --- SETUP FONT ---
	err = pdf.AddTTFFont("Roboto", "assets/fonts/Roboto-Regular.ttf")
	if err != nil {
		return nil, nil, fmt.Errorf("failed load font regular: %w", err)
	}
	err = pdf.AddTTFFont("Roboto-Bold", "assets/fonts/Roboto-Bold.ttf")
	if err != nil {
		return nil, nil, fmt.Errorf("failed load font bold: %w", err)
	}

	marginLeft := 30.0
	marginRight := 565.0
	contentWidth := marginRight - marginLeft // 535.0 pt

	startY := 30.0
	currentY := startY
	logoRendered := false

	// --- SECTION: HEADER ---
	if company.LogoURL != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, company.LogoURL, nil)

		if err == nil {
			resp, err := s.client.Do(req)
			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()

				imgHolder, err := gopdf.ImageHolderByReader(resp.Body)
				if err == nil {
					_ = pdf.ImageByHolder(imgHolder, marginLeft, startY, &gopdf.Rect{W: 70, H: 70})

					textStartX := marginLeft + 90.0

					pdf.SetXY(textStartX, startY+15)
					_ = pdf.SetFont("Roboto-Bold", "", 20)
					_ = pdf.Cell(nil, company.Name)

					pdf.SetXY(textStartX, startY+35)
					_ = pdf.SetFont("Roboto", "", 11)
					_ = pdf.Cell(nil, company.Address)

					pdf.SetXY(textStartX, startY+50)
					_ = pdf.Cell(nil, fmt.Sprintf("Telp: %s | Email: %s", company.PhoneNumber, company.Email))

					currentY = startY + 90
					logoRendered = true
				}
			}
		}
	}

	if !logoRendered {
		pdf.SetXY(marginLeft, startY)
		_ = pdf.SetFont("Roboto-Bold", "", 20)
		_ = pdf.CellWithOption(&gopdf.Rect{W: contentWidth, H: 25}, company.Name, gopdf.CellOption{Align: gopdf.Center})

		pdf.SetXY(marginLeft, startY+25)
		_ = pdf.SetFont("Roboto", "", 11)
		_ = pdf.CellWithOption(&gopdf.Rect{W: contentWidth, H: 15}, company.Address, gopdf.CellOption{Align: gopdf.Center})

		pdf.SetXY(marginLeft, startY+40)
		_ = pdf.CellWithOption(&gopdf.Rect{W: contentWidth, H: 15}, fmt.Sprintf("Telp: %s | Email: %s", company.PhoneNumber, company.Email), gopdf.CellOption{Align: gopdf.Center})

		currentY = startY + 70
	}

	pdf.SetLineWidth(1)
	pdf.Line(marginLeft, currentY, marginRight, currentY)
	currentY += 20

	// --- SECTION: EMPLOYEE INFO ---
	printInfo := func(x float64, y float64, label, value string) {
		pdf.SetXY(x, y)
		_ = pdf.SetFont("Roboto-Bold", "", 11)
		_ = pdf.Cell(nil, label)

		pdf.SetXY(x+70, y)
		_ = pdf.SetFont("Roboto", "", 11)
		_ = pdf.Cell(nil, ": "+value)
	}

	periodStr := payroll.PeriodDate.Format("January 2006")

	printInfo(marginLeft, currentY, "Name", payroll.Employee.FullName)
	printInfo(320, currentY, "Period", periodStr)
	currentY += 20

	printInfo(marginLeft, currentY, "NIK", payroll.Employee.NIK)
	printInfo(320, currentY, "Status", string(payroll.Status))
	currentY += 30

	// --- SECTION: PAYROLL TABLE ---
	halfWidth := contentWidth / 2
	col2X := marginLeft + halfWidth

	// Header Tabel
	pdf.SetFillColor(240, 240, 240)
	pdf.RectFromUpperLeftWithStyle(marginLeft, currentY, halfWidth, 25, "F")
	pdf.RectFromUpperLeftWithStyle(col2X, currentY, halfWidth, 25, "F")

	pdf.SetTextColor(0, 0, 0)

	pdf.SetXY(marginLeft, currentY)
	_ = pdf.SetFont("Roboto-Bold", "", 11)
	_ = pdf.CellWithOption(&gopdf.Rect{W: halfWidth, H: 25}, "  EARNINGS (PENDAPATAN)", gopdf.CellOption{Border: gopdf.AllBorders, Align: gopdf.Middle | gopdf.Left})

	pdf.SetXY(col2X, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: halfWidth, H: 25}, "  DEDUCTIONS (POTONGAN)", gopdf.CellOption{Border: gopdf.AllBorders, Align: gopdf.Middle | gopdf.Left})
	currentY += 25

	earnings, deductions, employerPaid := splitPayslipLines(payroll.Details)

	maxRows := len(earnings)
	if len(deductions) > maxRows {
		maxRows = len(deductions)
	}

	_ = pdf.SetFont("Roboto", "", 10)
	formatCurrency := func(amount float64) string {
		return fmt.Sprintf("Rp %s", utils.FormatNumber(amount))
	}

	rowH := 20.0
	labelW := 150.0
	valueW := halfWidth - labelW

	// Data Rows
	for i := 0; i < maxRows; i++ {
		// (Earnings)
		pdf.SetXY(marginLeft, currentY)
		if i < len(earnings) {
			_ = pdf.CellWithOption(&gopdf.Rect{W: labelW, H: rowH}, "   "+earnings[i].Title, gopdf.CellOption{Border: gopdf.Left, Align: gopdf.Middle | gopdf.Left})
			pdf.SetXY(marginLeft+labelW, currentY)
			_ = pdf.CellWithOption(&gopdf.Rect{W: valueW, H: rowH}, formatCurrency(earnings[i].Amount)+"   ", gopdf.CellOption{Border: gopdf.Right, Align: gopdf.Middle | gopdf.Right})
		} else {
			_ = pdf.CellWithOption(&gopdf.Rect{W: labelW, H: rowH}, "", gopdf.CellOption{Border: gopdf.Left})
			pdf.SetXY(marginLeft+labelW, currentY)
			_ = pdf.CellWithOption(&gopdf.Rect{W: valueW, H: rowH}, "", gopdf.CellOption{Border: gopdf.Right})
		}

		// (Deductions)
		pdf.SetXY(col2X, currentY)
		if i < len(deductions) {
			_ = pdf.CellWithOption(&gopdf.Rect{W: labelW, H: rowH}, "   "+deductions[i].Title, gopdf.CellOption{Border: gopdf.Left, Align: gopdf.Middle | gopdf.Left})
			pdf.SetXY(col2X+labelW, currentY)
			_ = pdf.CellWithOption(&gopdf.Rect{W: valueW, H: rowH}, formatCurrency(deductions[i].Amount)+"   ", gopdf.CellOption{Border: gopdf.Right, Align: gopdf.Middle | gopdf.Right})
		} else {
			_ = pdf.CellWithOption(&gopdf.Rect{W: labelW, H: rowH}, "", gopdf.CellOption{Border: gopdf.Left})
			pdf.SetXY(col2X+labelW, currentY)
			_ = pdf.CellWithOption(&gopdf.Rect{W: valueW, H: rowH}, "", gopdf.CellOption{Border: gopdf.Right})
		}
		currentY += rowH
	}

	// Total Row
	_ = pdf.SetFont("Roboto-Bold", "", 11)

	pdf.Line(marginLeft, currentY, marginRight, currentY)

	pdf.SetXY(marginLeft, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: labelW, H: 25}, "   Total Earnings", gopdf.CellOption{Border: gopdf.Left | gopdf.Bottom, Align: gopdf.Middle | gopdf.Left})
	pdf.SetXY(marginLeft+labelW, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: valueW, H: 25}, formatCurrency(payroll.TotalAllowance)+"   ", gopdf.CellOption{Border: gopdf.Right | gopdf.Bottom, Align: gopdf.Middle | gopdf.Right})

	pdf.SetXY(col2X, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: labelW, H: 25}, "   Total Deductions", gopdf.CellOption{Border: gopdf.Left | gopdf.Bottom, Align: gopdf.Middle | gopdf.Left})
	pdf.SetXY(col2X+labelW, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: valueW, H: 25}, formatCurrency(payroll.TotalDeduction)+"   ", gopdf.CellOption{Border: gopdf.Right | gopdf.Bottom, Align: gopdf.Middle | gopdf.Right})

	currentY += 40

	// --- SECTION: TAKE HOME PAY ---
	thpLabelW := 350.0
	thpValueW := contentWidth - thpLabelW

	pdf.SetFillColor(220, 230, 241)
	pdf.RectFromUpperLeftWithStyle(marginLeft, currentY, contentWidth, 30, "F")

	pdf.SetTextColor(0, 0, 0)

	_ = pdf.SetFont("Roboto-Bold", "", 14)
	pdf.SetXY(marginLeft, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: thpLabelW, H: 30}, "   TAKE HOME PAY ", gopdf.CellOption{Border: gopdf.Left | gopdf.Top | gopdf.Bottom, Align: gopdf.Middle | gopdf.Left})

	pdf.SetXY(marginLeft+thpLabelW, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: thpValueW, H: 30}, formatCurrency(payroll.NetSalary)+"   ", gopdf.CellOption{Border: gopdf.Right | gopdf.Top | gopdf.Bottom, Align: gopdf.Middle | gopdf.Right})

	currentY += 45

	// --- SECTION: PAID BY EMPLOYER ---
	if len(employerPaid) > 0 {
		pdf.SetXY(marginLeft, currentY)
		_ = pdf.SetFont("Roboto-Bold", "", 10)
		_ = pdf.Cell(nil, "PAID BY EMPLOYER (DITANGGUNG PERUSAHAAN)")
		currentY += 14

		pdf.SetXY(marginLeft, currentY)
		_ = pdf.SetFont("Roboto", "", 9)
		_ = pdf.Cell(nil, "Tidak termasuk take home pay")
		currentY += 14

		_ = pdf.SetFont("Roboto", "", 10)
		for _, d := range employerPaid {
			pdf.SetXY(marginLeft, currentY)
			_ = pdf.CellWithOption(&gopdf.Rect{W: labelW, H: 16}, "   "+d.Title, gopdf.CellOption{Align: gopdf.Middle | gopdf.Left})
			pdf.SetXY(marginLeft+labelW, currentY)
			_ = pdf.CellWithOption(&gopdf.Rect{W: valueW, H: 16}, formatCurrency(d.Amount)+"   ", gopdf.CellOption{Align: gopdf.Middle | gopdf.Right})
			currentY += 16
		}
	}
	currentY += 35

	// --- SECTION: SIGNATURE ---
	signatureX := marginRight - 150.0
	_ = pdf.SetFont("Roboto", "", 11)
	pdf.SetXY(signatureX, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: 150, H: 15}, "Authorized Signature,", gopdf.CellOption{Align: gopdf.Center})

	currentY += 70
	_ = pdf.SetFont("Roboto-Bold", "", 11)
	pdf.SetXY(signatureX, currentY)
	_ = pdf.CellWithOption(&gopdf.Rect{W: 150, H: 15}, "( HR Manager )", gopdf.CellOption{Border: gopdf.Top, Align: gopdf.Center})

	return pdf, payroll, nil
}

func (s *service) MarkAsPaid(ctx context.Context, id uint) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		payroll, err := s.repo.FindByID(ctx, id)
		if err != nil {
			return err
		}

		if payroll.Status == constants.PayrollStatusPaid {
			return nil
		}

		if err := s.repo.UpdateStatus(ctx, id, constants.PayrollStatusPaid); err != nil {
			return err
		}

		var deductedLoan float64
		for _, detail := range payroll.Details {
			if detail.Title == "Potongan Kasbon" && detail.Type == constants.DetailTypeDeduction {
				deductedLoan += detail.Amount
			}
		}

		if deductedLoan > 0 {
			loanMap, err := s.loan.GetBulkActiveLoansByEmployeeIds(ctx, []uint{payroll.EmployeeID})
			if err != nil {
				return fmt.Errorf("failed to fetch active loan: %w", err)
			}

			if activeLoan, exists := loanMap[payroll.EmployeeID]; exists {
				activeLoan.RemainingAmount -= deductedLoan
				if activeLoan.RemainingAmount <= 0 {
					activeLoan.RemainingAmount = 0
					activeLoan.Status = constants.LoanStatusPaidOff
				}

				if err := s.loan.Update(ctx, &activeLoan); err != nil {
					return fmt.Errorf("failed to update loan status: %w", err)
				}
			}
		}

		periodMonth := int(payroll.PeriodDate.Month())
		periodYear := payroll.PeriodDate.Year()
		if err := s.overtime.UpdateBulkStatusByEmployeeId(ctx, payroll.EmployeeID, periodMonth, periodYear, constants.OvertimeStatusPaid); err != nil {
			return fmt.Errorf("failed to update overtimes status to paid: %w", err)
		}

		go func() {
			_ = s.notification.SendNotification(
				utils.DetachContext(ctx),
				payroll.Employee.UserID,
				string(constants.NotificationTypePayrollPaid),
				"Payroll Sudah dibayarkan",
				fmt.Sprintf("Payroll %s sudah dibayarkan.", payroll.PeriodDate.Format(constants.PayrollTimeFormat)),
				id,
			)
		}()

		return nil
	})
}

func (s *service) BlastPayslipEmail(ctx context.Context, id uint) error {
	pdfBytes, payroll, err := s.generatePayslipPDFBytes(ctx, id)
	if err != nil {
		return fmt.Errorf("failed generate pdf: %w", err)
	}

	if payroll.Status != constants.PayrollStatusPaid {
		return fmt.Errorf("payroll status must paid")
	}

	if payroll.Employee.Email == "" {
		return fmt.Errorf("email required, make sure to update first")
	}

	periodStr := payroll.PeriodDate.Format(constants.PayrollTimeFormat)
	subject := fmt.Sprintf("Payslip: %s - %s", periodStr, payroll.Employee.FullName)
	fileName := fmt.Sprintf("Payslip_%s_%s.pdf", strings.ReplaceAll(payroll.Employee.FullName, " ", "-"), payroll.PeriodDate.Format("Jan2006"))

	htmlBody := fmt.Sprintf(`
		<h3>Hello %s,</h3>
		<p>Terlampir adalah slip gaji Anda untuk periode <strong>%s</strong>.</p>
		<p>Harap jaga kerahasiaan dokumen ini. Jika ada pertanyaan, silakan hubungi tim HR.</p>
		<br>
		<p>Salam,</p>
		<p><strong>HR Manager</strong></p>
	`, payroll.Employee.FullName, periodStr)

	err = s.email.SendWithAttachment(
		payroll.Employee.Email,
		subject,
		htmlBody,
		fileName,
		pdfBytes,
	)
	if err != nil {
		return fmt.Errorf("failed to send email %s: %w", payroll.Employee.Email, err)
	}

	return nil
}

func (s *service) generatePayslipPDFBytes(ctx context.Context, id uint) ([]byte, *Payroll, error) {
	pdf, payroll, err := s.GeneratePayslipPDF(ctx, id, 0)
	if err != nil {
		return nil, nil, err
	}

	pdfBytes := pdf.GetBytesPdf()

	return pdfBytes, payroll, nil
}

// splitPayslipLines groups payslip lines the way the payroll totals do: amounts paid by
// the employer are in neither total.
func splitPayslipLines(details []PayrollDetail) (earnings, deductions, employerPaid []PayrollDetail) {
	for _, d := range details {
		switch {
		case d.IsEmployerBorne:
			employerPaid = append(employerPaid, d)
		case d.Type == constants.DetailTypeAllowance:
			earnings = append(earnings, d)
		default:
			deductions = append(deductions, d)
		}
	}
	return earnings, deductions, employerPaid
}
