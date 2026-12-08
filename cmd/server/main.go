package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/rs/zerolog"

	inboundgrpc "api/internal/adapter/inbound/grpc"
	inboundhttp "api/internal/adapter/inbound/http"
	"api/internal/adapter/inbound/http/handler"
	inboundrest "api/internal/adapter/inbound/rest"
	"api/internal/adapter/logging"
	"api/internal/adapter/outbound/google"
	"api/internal/adapter/outbound/httpprobe"
	"api/internal/adapter/outbound/mailer"
	"api/internal/adapter/outbound/objectstore"
	"api/internal/adapter/outbound/password"
	"api/internal/adapter/outbound/pdf"
	"api/internal/adapter/outbound/postgres"
	"api/internal/adapter/outbound/redisclient"
	"api/internal/adapter/outbound/secretbox"
	"api/internal/adapter/outbound/turnstile"
	"api/internal/adapter/outbound/xlsx"
	"api/internal/config"
	"api/internal/core/domain"
	"api/internal/core/port"
	"api/internal/core/service"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg)

	dbClient, err := postgres.New(cfg.DatabaseURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize database pool")
	}
	defer dbClient.Close()

	redisClient := redisclient.New(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB, logger)
	defer redisClient.Close()

	logStartupConnection(logger, "database", dbClient, cfg.PingTimeout)
	logStartupConnection(logger, "redis", redisClient, cfg.PingTimeout)

	healthService := service.NewHealthService(dbClient, redisClient, cfg.AppName, cfg.PingTimeout)
	healthHandler := handler.NewHealthHandler(healthService, logger)

	production := cfg.AppEnv == "production"
	captcha := turnstile.New(cfg.TurnstileSecretKey, production, logger)
	secrets, err := secretbox.New(cfg.SecretsKey, 1)
	if err != nil {
		logger.Fatal().Err(err).Msg("invalid secrets key")
	}
	if !secrets.Ready() {
		logger.Warn().Msg("APP__SECRETS__KEY is empty: authenticator apps (TOTP) cannot be enrolled or checked")
	}
	mail, err := mailer.New(mailer.Config{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Password: cfg.SMTPPassword, From: cfg.SMTPFrom}, production, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("invalid smtp settings")
	}
	googleOAuth := google.New(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL)
	if !googleOAuth.Configured() {
		logger.Warn().Msg("APP__GOOGLE__OAUTH__* is incomplete: sign in with Google is off")
	}
	authService, err := service.NewAuthService(postgres.NewAuthRepository(dbClient), password.NewArgon2id(), captcha, secrets, mail, googleOAuth,
		service.AuthConfig{SessionTTL: cfg.SessionTTL, SiteURL: cfg.SiteURL, Production: production}, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize auth service")
	}
	authHandler := handler.NewAuthHandler(authService, logger)

	// Live events go out through Redis Streams, so open pages refresh without polling:
	// liveService.Notify(ctx, service.EventSystemPing, map[string]string{"id": "..."})
	liveService := service.NewLiveService(redisclient.NewLiveBus(redisClient), logger)
	liveHandler := handler.NewLiveHandler(liveService, logger)

	// Files of announcements live in AIStor; the bucket is created on first start
	store, err := objectstore.New(objectstore.Config{Endpoint: cfg.StorageEndpoint, AccessKey: cfg.StorageAccessKey, SecretKey: cfg.StorageSecretKey, UseSSL: cfg.StorageUseSSL, Region: cfg.StorageRegion, Bucket: cfg.StorageBucket})
	if err != nil {
		logger.Fatal().Err(err).Msg("invalid storage settings")
	}
	if !store.Ready() {
		logger.Warn().Msg("APP__STORAGE__* is incomplete: announcements cannot carry files")
	} else {
		bucketCtx, cancelBucket := context.WithTimeout(context.Background(), 10*time.Second)
		if err := store.EnsureBucket(bucketCtx); err != nil {
			logger.Warn().Err(err).Str("bucket", cfg.StorageBucket).Msg("storage bucket check failed")
		} else {
			logger.Info().Str("component", "storage").Str("bucket", cfg.StorageBucket).Msg("connection established")
		}
		cancelBucket()
	}
	announcementService := service.NewAnnouncementService(postgres.NewAnnouncementRepository(dbClient), authService, store, liveService, logger)
	announcementHandler := handler.NewAnnouncementHandler(announcementService, logger)
	attachmentService := service.NewAttachmentService(postgres.NewAttachmentRepository(dbClient), authService, store, logger)
	attachmentHandler := handler.NewAttachmentHandler(attachmentService, logger)
	academicService := service.NewAcademicService(postgres.NewAcademicRepository(dbClient), authService, liveService, logger)
	auditService := service.NewAuditService(postgres.NewAuditRepository(dbClient), authService, logger)
	// Sign-in history (Configuración › Auditoría › Accesos)
	authService.SetAccessRecorder(auditService)
	academicService.SetAudit(auditService)
	curriculumRepo := postgres.NewCurriculumRepository(dbClient)
	curriculumService := service.NewCurriculumService(curriculumRepo, academicService)
	peopleRepo := postgres.NewPeopleRepository(dbClient)
	peopleService := service.NewPeopleService(peopleRepo, curriculumRepo, academicService)
	staffRepo, teachingRepo := postgres.NewStaffRepository(dbClient), postgres.NewTeachingRepository(dbClient)
	staffService := service.NewStaffService(staffRepo, teachingRepo, peopleRepo, academicService)
	teachingService := service.NewTeachingService(teachingRepo, staffRepo, curriculumRepo, academicService)
	attendanceService := service.NewAttendanceService(postgres.NewAttendanceRepository(dbClient), teachingRepo, staffRepo, academicService)
	assessmentService := service.NewAssessmentService(postgres.NewAssessmentRepository(dbClient), teachingRepo, attendanceService, academicService)
	closingService := service.NewClosingService(postgres.NewClosingRepository(dbClient), assessmentService)
	examsService := service.NewExamsService(postgres.NewExamsRepository(dbClient), assessmentService)
	programsService := service.NewProgramsService(postgres.NewProgramsRepository(dbClient), assessmentService)
	wellbeingService := service.NewWellbeingService(postgres.NewWellbeingRepository(dbClient), attendanceService)
	reportsService := service.NewReportsService(postgres.NewReportsRepository(dbClient), assessmentService)
	financeService := service.NewFinanceService(postgres.NewFinanceRepository(dbClient), assessmentService)
	apafaService := service.NewApafaService(postgres.NewApafaRepository(dbClient), authService, announcementService, liveService)
	institutionService := service.NewInstitutionService(postgres.NewInstitutionRepository(dbClient), authService, liveService, auditService)
	// Cover images of the public sites live in the same storage as the announcements' files
	institutionService.SetStore(store)
	classroomService := service.NewClassroomService(postgres.NewClassroomRepository(dbClient), authService, liveService, auditService)
	// Participation and permanence of the distance form (phase E5); its dropout alerts join the wellbeing inbox
	participationService := service.NewParticipationService(postgres.NewParticipationRepository(dbClient), authService, liveService, auditService)
	wellbeingService.SetParticipation(participationService)
	// Virtual tutoring (phase E6): tutors in force, sessions, messages and SAANEE referrals
	wellbeingService.SetTutoring(postgres.NewTutoringRepository(dbClient))
	// DRE compliance (phase E8): equipment, verification matrices, the two technical reports and the uptime log
	complianceService := service.NewComplianceService(service.ComplianceDeps{Repo: postgres.NewComplianceRepository(dbClient), Institution: postgres.NewInstitutionRepository(dbClient),
		Auth: authService, Files: postgres.NewAttachmentRepository(dbClient), Store: store, Render: pdf.NewRenderer(), Probe: httpprobe.New(10*time.Second, !production),
		Live: liveService, Audit: auditService, Logger: logger})
	uptimeCtx, stopUptime := context.WithCancel(context.Background())
	defer stopUptime()
	go complianceService.RunUptime(uptimeCtx, cfg.UptimeInterval)
	classroomService.SetGrades(assessmentService)
	// Live sessions (clases en vivo): live classes, virtual tutoring and psychology appointments, on the platform
	// (LiveKit) or on an external link (Google Meet)
	meetingsService := service.NewMeetingService(postgres.NewMeetingsRepository(dbClient), authService, classroomService, wellbeingService,
		service.LiveKitConfig{URL: cfg.LiveKitURL, APIKey: cfg.LiveKitAPIKey, APISecret: cfg.LiveKitAPISecret})
	// Classroom files: who teaches the room, the student's grade and open unit, a hand-in still in progress
	attachmentService.SetGuard(domain.OwnerClassroomItem, classroomService.ItemAttachmentGuard)
	attachmentService.SetGuard(domain.OwnerSubmission, classroomService.SubmissionAttachmentGuard)
	documentService := service.NewDocumentService(service.DocumentDeps{Render: pdf.NewRenderer(), Sheets: xlsx.NewRenderer(), Docs: postgres.NewDocumentRepository(dbClient),
		Staff: staffRepo, SiteURL: cfg.SiteURL}, assessmentService, closingService, teachingService, financeService)
	documentService.SetPeople(peopleService)
	documentService.SetParticipation(participationService)
	// Public attention (M01 C3 contact, M01 C5 Libro de Reclamaciones): the site's forms and their inboxes in the panel
	attentionService := service.NewAttentionService(postgres.NewAttentionRepository(dbClient), captcha, mail, authService, auditService, logger)

	app := fiber.New(fiber.Config{
		AppName: cfg.AppName,
		// Announcements carry up to 40 MB of images and PDFs; larger bodies never reach a handler
		BodyLimit: 45 << 20,
		// Client IP comes from X-Forwarded-For only when the request arrives from a trusted proxy (lt-edu-app)
		TrustProxy:         true,
		TrustProxyConfig:   fiber.TrustProxyConfig{Proxies: cfg.TrustedProxies, Loopback: true, Private: true},
		ProxyHeader:        fiber.HeaderXForwardedFor,
		EnableIPValidation: true,
	})

	app.Use(requestid.New())
	app.Use(recover.New())
	app.Use(logging.FiberMiddleware(logger))

	// REST gateway: each REST call becomes a call to this API's own gRPC port, so both share interceptors and services
	restGateway, err := inboundrest.New(context.Background(), "localhost:"+cfg.GRPCPort, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to build rest gateway")
	}
	defer restGateway.Close()

	inboundhttp.RegisterRoutes(app, inboundhttp.Handlers{
		Health:           healthHandler,
		Auth:             authHandler,
		Announcements:    announcementHandler,
		Attachments:      attachmentHandler,
		Sites:            handler.NewSiteHandler(institutionService, logger),
		Live:             liveHandler,
		Attention:        handler.NewAttentionHandler(attentionService, logger),
		LiveKit:          handler.NewLiveKitWebhookHandler(meetingsService, logger),
		WebSocketOrigins: cfg.WSOrigins,
		Development:      !production,
		REST:             restGateway,
		OpenAPI:          inboundrest.OpenAPI,
		SwaggerUI:        inboundrest.SwaggerUI,
	})

	// gRPC for lt-edu-app's server, on its own port next to the HTTP API
	grpcListener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		logger.Fatal().Err(err).Str("port", cfg.GRPCPort).Msg("failed to open grpc port")
	}
	grpcServer := inboundgrpc.New(inboundgrpc.Services{Health: healthService, Announcements: announcementService, Academic: academicService, Curricula: curriculumService, People: peopleService, Staff: staffService, Teaching: teachingService, Attendance: attendanceService, Assessment: assessmentService, Closing: closingService, Exams: examsService, Programs: programsService, Finance: financeService, Wellbeing: wellbeingService, Reports: reportsService, Documents: documentService, Apafa: apafaService, Institution: institutionService, Audit: auditService, Classroom: classroomService, Meetings: meetingsService, Participation: participationService, Compliance: complianceService, Attention: attentionService}, inboundgrpc.Config{TrustedProxies: cfg.TrustedProxies, Development: !production}, logger)
	defer grpcServer.GracefulStop()
	go func() {
		logger.Info().Str("port", cfg.GRPCPort).Msg("starting grpc server")
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Fatal().Err(err).Msg("grpc server stopped")
		}
	}()

	// SIGINT/SIGTERM (docker stop, a redeploy) drain the open requests, then the deferred closes run
	stop, cancelStop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelStop()
	go func() {
		<-stop.Done()
		logger.Info().Msg("shutting down")
		if err := app.ShutdownWithTimeout(15 * time.Second); err != nil {
			logger.Warn().Err(err).Msg("http shutdown did not finish in time")
		}
	}()

	logger.Info().Str("port", cfg.Port).Str("env", cfg.AppEnv).Msg("starting server")

	if err := app.Listen(":" + cfg.Port); err != nil {
		logger.Fatal().Err(err).Msg("server stopped")
	}
	logger.Info().Msg("server stopped")
}

func logStartupConnection(logger zerolog.Logger, name string, pinger port.Pinger, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := pinger.Ping(ctx); err != nil {
		logger.Warn().Str("component", name).Err(err).Msg("connection check failed at startup")
		return false
	}

	logger.Info().Str("component", name).Msg("connection established")
	return true
}
