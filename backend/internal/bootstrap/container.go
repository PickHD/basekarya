package bootstrap

import (
	"basekarya-backend/internal/config"
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/middleware"
	"basekarya-backend/internal/modules/announcement"
	"basekarya-backend/internal/modules/asset"
	"basekarya-backend/internal/modules/attendance"
	"basekarya-backend/internal/modules/auth"
	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/contract"
	"basekarya-backend/internal/modules/department"
	"basekarya-backend/internal/modules/finance"
	"basekarya-backend/internal/modules/health"
	"basekarya-backend/internal/modules/leave"
	"basekarya-backend/internal/modules/loan"
	"basekarya-backend/internal/modules/master"
	"basekarya-backend/internal/modules/notification"
	"basekarya-backend/internal/modules/onboarding"
	"basekarya-backend/internal/modules/overtime"
	"basekarya-backend/internal/modules/payroll"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/internal/modules/recruitment"
	"basekarya-backend/internal/modules/reimbursement"
	"basekarya-backend/internal/modules/subscription"
	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/internal/modules/user"
)

type Container struct {
	Config       *config.Config
	DB           *infrastructure.GormConnectionProvider
	Storage      *infrastructure.MinioStorageProvider
	JWT          *infrastructure.JwtProvider
	Bcrypt       *infrastructure.BcryptHasher
	Location     *infrastructure.NominatimFetcher
	WebsocketHub *infrastructure.Hub
	Redis        *infrastructure.RedisClientProvider
	Email        *infrastructure.EmailProvider
	Excel        infrastructure.ExcelProvider

	HealthCheckHandler   *health.Handler
	AuthHandler          *auth.Handler
	UserHandler          *user.Handler
	AttendanceHandler    *attendance.Handler
	MasterHandler        *master.Handler
	ReimbursementHandler *reimbursement.Handler
	PayrollHandler       *payroll.Handler
	LeaveHandler         *leave.Handler
	NotificationHandler  *notification.Handler
	CompanyHandler       *company.Handler
	LoanHandler          *loan.Handler
	OvertimeHandler      *overtime.Handler
	RbacHandler          *rbac.Handler
	AnnouncementHandler  *announcement.Handler
	ContractHandler      *contract.Handler
	DepartmentHandler    *department.Handler
	RecruitmentHandler   *recruitment.Handler
	OnboardingHandler    *onboarding.Handler
	FinanceHandler       *finance.Handler
	AssetHandler         *asset.Handler
	SubscriptionHandler  *subscription.Handler
	TaxHandler           *tax.Handler
	BpjsHandler          *bpjs.Handler

	AuthMiddleware        *middleware.AuthMiddleware
	RateLimiterMiddleware *middleware.RateLimiterMiddleware
	SubscriptionMiddleware *middleware.SubscriptionMiddleware

	GeocodeWorker         attendance.GeocodeWorker
	LeaveScheduler        leave.Scheduler
	NotificationScheduler notification.Scheduler
	ContractScheduler      contract.Scheduler
	SubscriptionScheduler  subscription.Scheduler
}

func NewContainer() (*Container, error) {
	cfg := config.Load()

	db := infrastructure.NewGormConnection(&cfg.Database)
	storage := infrastructure.NewMinioStorage(&cfg.Minio)
	jwt := infrastructure.NewJWTProvider(&cfg.JWT)
	bcrypt := infrastructure.NewBcryptHasher(12)
	cronScheduler := infrastructure.NewCronProvider()
	redis := infrastructure.NewRedisClient(&cfg.Redis)
	transactionManager := infrastructure.NewGormTransactionManager(db.GetDB())
	httpClient := infrastructure.NewHttpClientProvider()
	nominatim := infrastructure.NewNominatimFetcher(&cfg.ExternalServiceConfig, httpClient.GetClient())
	email := infrastructure.NewEmailProvider(&cfg.Email)
	excel := infrastructure.NewExcelProvider()

	wsHub := infrastructure.NewHub(redis.GetClient())
	geocodeWorker := attendance.NewGeocodeWorker(db.GetDB(), nominatim, 100)

	healthRepo := health.NewRepository(db.GetDB())
	userRepo := user.NewRepository(db.GetDB())
	attendanceRepo := attendance.NewRepository(db.GetDB())
	masterRepo := master.NewRepository(db.GetDB())
	departmentRepo := department.NewRepository(db.GetDB())
	reimburseRepo := reimbursement.NewRepository(db.GetDB())
	payrollRepo := payroll.NewRepository(db.GetDB())
	leaveRepo := leave.NewRepository(db.GetDB())
	notificationRepo := notification.NewRepository(db.GetDB())
	companyRepo := company.NewRepository(db.GetDB())
	loanRepo := loan.NewRepository(db.GetDB())
	overtimeRepo := overtime.NewRepository(db.GetDB())
	rbacRepo := rbac.NewRepository(db.GetDB())
	contractRepo := contract.NewRepository(db.GetDB())
	recruitmentRepo := recruitment.NewRepository(db.GetDB())
	onboardingRepo := onboarding.NewRepository(db.GetDB())
	financeRepo := finance.NewRepository(db.GetDB())
	astRepo := asset.NewRepository(db.GetDB())
	subscriptionRepo := subscription.NewRepository(db.GetDB())
	planCache := subscription.NewPlanCacheService(db.GetDB(), redis)
	taxRepo := tax.NewRepository(db.GetDB())
	bpjsRepo := bpjs.NewRepository(db.GetDB())
	taxSvc := tax.NewService(taxRepo)
	bpjsSvc := bpjs.NewService(bpjsRepo)
	subscriptionMW := middleware.NewSubscriptionMiddleware(planCache)

	healthSvc := health.NewService(healthRepo)
	notificationSvc := notification.NewService(wsHub, notificationRepo)
	authSvc := auth.NewService(userRepo, bcrypt, jwt, redis, email, companyRepo, rbacRepo, masterRepo)
	attendanceSvc := attendance.NewService(attendanceRepo, userRepo, storage, geocodeWorker, transactionManager, excel)
	masterSvc := master.NewService(masterRepo, redis)
	departmentSvc := department.NewService(departmentRepo, redis)
	payrollSvc := payroll.NewService(payrollRepo, userRepo, reimburseRepo, attendanceRepo, companyRepo, notificationSvc, transactionManager, httpClient.GetClient(), email, loanRepo, overtimeRepo, taxSvc, bpjsSvc)
	leaveSvc := leave.NewService(leaveRepo, storage, notificationSvc, userRepo, transactionManager, excel)
	userSvc := user.NewService(userRepo, bcrypt, storage, redis, leaveSvc, transactionManager, subscriptionMW, email)
	reimburseSvc := reimbursement.NewService(reimburseRepo, storage, notificationSvc, userRepo, transactionManager, excel)
	companySvc := company.NewService(companyRepo, redis, storage)
	loanSvc := loan.NewService(loanRepo, notificationSvc, userRepo, transactionManager, excel)
	overtimeSvc := overtime.NewService(overtimeRepo, notificationSvc, userRepo, transactionManager, excel)
	rbacSvc := rbac.NewService(rbacRepo, redis, companyRepo, transactionManager)
	announcementSvc := announcement.NewService(userRepo, notificationSvc)
	contractSvc := contract.NewService(contractRepo, storage, notificationSvc, userRepo, excel)
	onboardingSvc := onboarding.NewService(onboardingRepo, notificationSvc, userSvc, email, companyRepo, rbacRepo, departmentRepo, masterRepo, transactionManager)
	recruitmentSvc := recruitment.NewService(recruitmentRepo, storage, notificationSvc, userRepo, onboardingSvc, transactionManager)
	astSvc := asset.NewService(astRepo, notificationSvc, userRepo, transactionManager, excel)
	financeSvc := finance.NewService(financeRepo, notificationSvc, userRepo, transactionManager, excel)
	subscriptionSvc := subscription.NewService(subscriptionRepo, companyRepo, rbacRepo, userRepo, planCache, storage, transactionManager)

	healthHandler := health.NewHandler(healthSvc)
	authHandler := auth.NewHandler(authSvc)
	userHandler := user.NewHandler(userSvc)
	attendanceHandler := attendance.NewHandler(attendanceSvc)
	masterHandler := master.NewHandler(masterSvc)
	departmentHandler := department.NewHandler(departmentSvc)
	reimburseHandler := reimbursement.NewHandler(reimburseSvc)
	payrollHandler := payroll.NewHandler(payrollSvc)
	leaveHandler := leave.NewHandler(leaveSvc)
	notificationHandler := notification.NewHandler(wsHub, notificationSvc)
	companyHandler := company.NewHandler(companySvc)
	loanHandler := loan.NewHandler(loanSvc)
	overtimeHandler := overtime.NewHandler(overtimeSvc)
	rbacHandler := rbac.NewHandler(rbacSvc)
	announcementHandler := announcement.NewHandler(announcementSvc)
	contractHandler := contract.NewHandler(contractSvc)
	recruitmentHandler := recruitment.NewHandler(recruitmentSvc)
	onboardingHandler := onboarding.NewHandler(onboardingSvc)
	assetHandler := asset.NewHandler(astSvc)
	financeHandler := finance.NewHandler(financeSvc)
	subscriptionHandler := subscription.NewHandler(subscriptionSvc)
	taxHandler := tax.NewHandler(taxSvc)
	bpjsHandler := bpjs.NewHandler(bpjsSvc)

	authMiddleware := middleware.NewAuthMiddleware(jwt, userRepo)
	rateLimiterMiddleware := middleware.NewRateLimiterMiddleware()
	subscriptionMiddleware := subscriptionMW

	leaveScheduler := leave.NewScheduler(cronScheduler, leaveSvc)
	notificationScheduler := notification.NewScheduler(cronScheduler, notificationSvc)
	contractScheduler := contract.NewScheduler(cronScheduler, contractSvc)
	subscriptionScheduler := subscription.NewScheduler(cronScheduler, subscriptionRepo, planCache)

	return &Container{
		Config:       cfg,
		DB:           db,
		Storage:      storage,
		JWT:          jwt,
		Bcrypt:       bcrypt,
		Location:     nominatim,
		WebsocketHub: wsHub,
		Redis:        redis,
		Email:        email,
		Excel:        excel,

		HealthCheckHandler:   healthHandler,
		AuthHandler:          authHandler,
		UserHandler:          userHandler,
		AttendanceHandler:    attendanceHandler,
		MasterHandler:        masterHandler,
		ReimbursementHandler: reimburseHandler,
		PayrollHandler:       payrollHandler,
		LeaveHandler:         leaveHandler,
		NotificationHandler:  notificationHandler,
		CompanyHandler:       companyHandler,
		LoanHandler:          loanHandler,
		OvertimeHandler:      overtimeHandler,
		RbacHandler:          rbacHandler,
		AnnouncementHandler:  announcementHandler,
		ContractHandler:      contractHandler,
		DepartmentHandler:    departmentHandler,
		RecruitmentHandler:   recruitmentHandler,
		OnboardingHandler:    onboardingHandler,
		FinanceHandler:       financeHandler,
		AssetHandler:         assetHandler,
		SubscriptionHandler:  subscriptionHandler,
		TaxHandler:           taxHandler,
		BpjsHandler:          bpjsHandler,

		AuthMiddleware:        authMiddleware,
		RateLimiterMiddleware: rateLimiterMiddleware,
		SubscriptionMiddleware: subscriptionMiddleware,

		GeocodeWorker:         geocodeWorker,
		LeaveScheduler:        leaveScheduler,
		NotificationScheduler: notificationScheduler,
		ContractScheduler:      contractScheduler,
		SubscriptionScheduler:  subscriptionScheduler,
	}, nil
}

// Close properly closes all resources
func (c *Container) Close() error {
	if c.DB != nil {
		return c.DB.Close()
	}

	if c.GeocodeWorker != nil {
		c.GeocodeWorker.Stop()
	}

	if c.LeaveScheduler != nil {
		c.LeaveScheduler.Stop()
	}

	if c.NotificationScheduler != nil {
		c.NotificationScheduler.Stop()
	}

	if c.ContractScheduler != nil {
		c.ContractScheduler.Stop()
	}

	if c.SubscriptionScheduler != nil {
		c.SubscriptionScheduler.Stop()
	}

	if c.Redis != nil {
		c.Redis.Close()
	}

	return nil
}
