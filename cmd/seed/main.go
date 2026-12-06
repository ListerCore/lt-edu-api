// Command seed loads the data the platform starts with into a migrated database: the demo data (the files of
// migrations/seed and the Go demo steps; each runs once, a later run only applies what was added since) unless
// APP__SEED__DEMO=false, the client's institution of APP__INSTITUTION__* when set, then the superadmin of
// APP__ADMIN__*.
// The Docker entrypoint runs it after migrate up, before the server starts.
package main

import (
	"context"
	"regexp"
	"slices"
	"time"

	"github.com/rs/zerolog"

	"api/internal/adapter/logging"
	"api/internal/adapter/outbound/password"
	"api/internal/adapter/outbound/postgres"
	"api/internal/config"
	"api/internal/core/domain"
	"api/internal/core/service"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// The superadmin needs an Argon2id hash, so it is seeded from Go rather than SQL. An existing account keeps
	// its password; the seed only guarantees the account and its role
	db, err := postgres.New(cfg.DatabaseURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize database pool")
	}
	defer db.Close()
	// A client's own deployment starts empty (APP__SEED__DEMO=false): only the superadmin, who then creates the
	// institution from the panel. The public demo keeps its sample data (default true)
	if cfg.SeedDemo {
		seedDemo(ctx, db, cfg, logger)
	} else {
		logger.Info().Msg("APP__SEED__DEMO=false: demo data skipped")
	}

	// The client's institution (APP__INSTITUTION__*), once: the panel edits it afterwards
	if cfg.InstitutionSlug != "" {
		ensureInstitution(ctx, db, cfg, logger)
	}

	auth, err := service.NewAuthService(postgres.NewAuthRepository(db), password.NewArgon2id(), nil, nil, nil, nil, service.AuthConfig{}, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize auth service")
	}
	if cfg.AdminEmail == "" {
		logger.Warn().Msg("APP__ADMIN__EMAIL is empty: no superadmin seeded")
		return
	}
	if err := auth.EnsureSuperadmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		logger.Fatal().Err(err).Msg("superadmin seed failed")
	}
	logger.Info().Str("email", cfg.AdminEmail).Msg("superadmin ready")
}

// institutionKinds are the values of iam.institutions.kind
var institutionKinds = []string{domain.KindEBR, domain.KindEBA, domain.KindEBE, domain.KindCEPRE, domain.KindInstitute}

var institutionSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ensureInstitution creates the institution of APP__INSTITUTION__* when missing. A bad value stops the start: the
// deployment would otherwise come up without the institution its site and panel open
func ensureInstitution(ctx context.Context, db *postgres.Client, cfg config.Config, logger zerolog.Logger) {
	slug, name, kind := cfg.InstitutionSlug, cfg.InstitutionName, cfg.InstitutionKind
	switch {
	case len(slug) > 63 || !institutionSlug.MatchString(slug):
		logger.Fatal().Str("slug", slug).Msg("APP__INSTITUTION__SLUG: lowercase letters, digits and single hyphens (e.g. ceba-joseph-lister)")
	case name == "" || len([]rune(name)) > 200:
		logger.Fatal().Msg("APP__INSTITUTION__NAME is required (up to 200 characters)")
	case !slices.Contains(institutionKinds, kind):
		logger.Fatal().Str("kind", kind).Strs("allowed", institutionKinds).Msg("APP__INSTITUTION__KIND is not a known kind")
	}
	created, err := postgres.NewInstitutionRepository(db).EnsureInstitution(ctx, slug, name, kind)
	if err != nil {
		logger.Fatal().Err(err).Msg("institution seed failed")
	}
	if created {
		logger.Info().Str("slug", slug).Str("kind", kind).Msg("institution created")
	}
	logger.Info().Str("slug", slug).Msg("institution ready")
}

// seedDemo loads the sample institutions and their data (demo.listercore.es): the files of migrations/seed, then the
// Go steps that need the services. Each runs once; a later run only applies what was added since
func seedDemo(ctx context.Context, db *postgres.Client, cfg config.Config, logger zerolog.Logger) {
	seeder, err := postgres.NewSeeder(cfg.DatabaseURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize seeder")
	}
	defer seeder.Close()

	applied, err := seeder.Run(ctx)
	for _, name := range applied {
		logger.Info().Str("file", name).Msg("seeded")
	}
	if err != nil {
		logger.Fatal().Err(err).Msg("seed failed")
	}
	if len(applied) == 0 {
		logger.Info().Msg("seed files: no change")
	}

	// Demo study plans come from the templates in Go (the same ones the panel offers), once
	ran, err := seeder.RunOnce(ctx, "go:0005_demo_curricula", func(ctx context.Context) error {
		n, err := service.SeedDemo(ctx, postgres.NewAcademicRepository(db), postgres.NewCurriculumRepository(db), []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("plans", n).Msg("demo study plans seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo study plans seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0005_demo_curricula").Msg("seeded")
	}
	// Demo students, guardians and enrollments, once (after the plans: institute enrollments take their units)
	ran, err = seeder.RunOnce(ctx, "go:0006_demo_people", func(ctx context.Context) error {
		n, err := service.SeedDemoPeople(ctx, postgres.NewAcademicRepository(db), postgres.NewCurriculumRepository(db), postgres.NewPeopleRepository(db), []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("students", n).Msg("demo students seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo students seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0006_demo_people").Msg("seeded")
	}
	// Demo staff, school day, teaching load and an automatic timetable, once
	ran, err = seeder.RunOnce(ctx, "go:0007_demo_teaching", func(ctx context.Context) error {
		academicRepo, curriculumRepo := postgres.NewAcademicRepository(db), postgres.NewCurriculumRepository(db)
		academic := service.NewAcademicService(academicRepo, nil, service.NewLiveService(nil, logger), logger)
		staffRepo := postgres.NewStaffRepository(db)
		teaching := service.NewTeachingService(postgres.NewTeachingRepository(db), staffRepo, curriculumRepo, academic)
		n, err := service.SeedDemoTeaching(ctx, academic, teaching, staffRepo, []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("classes", n).Msg("demo timetables seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo teaching seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0007_demo_teaching").Msg("seeded")
	}
	// Demo attendance of the last weeks (gate, justifications, staff and classes), once
	ran, err = seeder.RunOnce(ctx, "go:0008_demo_attendance", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo, attendanceRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db), postgres.NewAttendanceRepository(db)
		attendance := service.NewAttendanceService(attendanceRepo, teachingRepo, staffRepo, academic)
		n, err := service.SeedDemoAttendance(ctx, attendance, attendanceRepo, []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("days", n).Msg("demo attendance seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo attendance seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0008_demo_attendance").Msg("seeded")
	}
	// Demo grades: closed terms complete, part of the running one, evaluations 0–20 in IEST and CEPRE, once
	ran, err = seeder.RunOnce(ctx, "go:0009_demo_assessment", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db)
		attendance := service.NewAttendanceService(postgres.NewAttendanceRepository(db), teachingRepo, staffRepo, academic)
		assessmentRepo := postgres.NewAssessmentRepository(db)
		assessment := service.NewAssessmentService(assessmentRepo, teachingRepo, attendance, academic)
		n, err := service.SeedDemoAssessment(ctx, assessment, assessmentRepo, []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("marks", n).Msg("demo grades seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo grades seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0009_demo_assessment").Msg("seeded")
	}
	// The last grade of primaria and secundaria with the running term complete, to preview the year closing, once
	ran, err = seeder.RunOnce(ctx, "go:0010_demo_closing", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db)
		attendance := service.NewAttendanceService(postgres.NewAttendanceRepository(db), teachingRepo, staffRepo, academic)
		assessmentRepo := postgres.NewAssessmentRepository(db)
		n, err := service.SeedDemoClosing(ctx, service.NewAssessmentService(assessmentRepo, teachingRepo, attendance, academic), assessmentRepo, "demo-ebr")
		logger.Info().Int("marks", n).Msg("demo closing levels seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo closing seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0010_demo_closing").Msg("seeded")
	}
	// The academy's question bank, mock exams with answer sheets and former students who got in, once
	ran, err = seeder.RunOnce(ctx, "go:0011_demo_exams", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db)
		attendance := service.NewAttendanceService(postgres.NewAttendanceRepository(db), teachingRepo, staffRepo, academic)
		assessment := service.NewAssessmentService(postgres.NewAssessmentRepository(db), teachingRepo, attendance, academic)
		examsRepo := postgres.NewExamsRepository(db)
		n, err := service.SeedDemoExams(ctx, service.NewExamsService(examsRepo, assessment), examsRepo, "demo-cepre")
		logger.Info().Int("sheets", n).Msg("demo mock exams seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo exams seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0011_demo_exams").Msg("seeded")
	}
	// The institute's record: past semesters, work placements, modular certificates and graduates, once
	ran, err = seeder.RunOnce(ctx, "go:0012_demo_programs", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db)
		attendance := service.NewAttendanceService(postgres.NewAttendanceRepository(db), teachingRepo, staffRepo, academic)
		assessment := service.NewAssessmentService(postgres.NewAssessmentRepository(db), teachingRepo, attendance, academic)
		programsRepo := postgres.NewProgramsRepository(db)
		n, err := service.SeedDemoPrograms(ctx, service.NewProgramsService(programsRepo, assessment), programsRepo, "demo-institute")
		logger.Info().Int("certificates", n).Msg("demo programs seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo programs seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0012_demo_programs").Msg("seeded")
	}
	// Fee plans, schedules, discounts, payments and reminders of the running periods, once
	ran, err = seeder.RunOnce(ctx, "go:0013_demo_finance", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db)
		attendance := service.NewAttendanceService(postgres.NewAttendanceRepository(db), teachingRepo, staffRepo, academic)
		assessment := service.NewAssessmentService(postgres.NewAssessmentRepository(db), teachingRepo, attendance, academic)
		financeRepo := postgres.NewFinanceRepository(db)
		n, err := service.SeedDemoFinance(ctx, service.NewFinanceService(financeRepo, assessment), financeRepo, []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("payments", n).Msg("demo finance seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo finance seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0013_demo_finance").Msg("seeded")
	}
	// Tutoring, psychology, discipline and special-education plans and therapies, once
	ran, err = seeder.RunOnce(ctx, "go:0014_demo_wellbeing", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db)
		attendance := service.NewAttendanceService(postgres.NewAttendanceRepository(db), teachingRepo, staffRepo, academic)
		wellbeingRepo := postgres.NewWellbeingRepository(db)
		n, err := service.SeedDemoWellbeing(ctx, service.NewWellbeingService(wellbeingRepo, attendance), wellbeingRepo, []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("records", n).Msg("demo wellbeing seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo wellbeing seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0014_demo_wellbeing").Msg("seeded")
	}
	// The whole running periods' attendance, and marks and paid fees for the closed years, for the reports board
	ran, err = seeder.RunOnce(ctx, "go:0015_demo_reports", func(ctx context.Context) error {
		n, err := service.SeedDemoReports(ctx, postgres.NewReportsRepository(db), postgres.NewAcademicRepository(db).InstitutionBySlug, []string{"demo-ebr", "demo-eba", "demo-ebe", "demo-cepre", "demo-institute"})
		logger.Info().Int("records", n).Msg("demo reports history seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo reports seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0015_demo_reports").Msg("seeded")
	}
	// Official header of the report cards: DRE, UGEL, modular code and logo
	ran, err = seeder.RunOnce(ctx, "go:0016_demo_profiles", func(ctx context.Context) error {
		n, err := service.SeedDemoProfiles(ctx, postgres.NewAcademicRepository(db))
		logger.Info().Int("institutions", n).Msg("demo profiles seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo profiles seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0016_demo_profiles").Msg("seeded")
	}
	// The CEBA and CEBE demos are public: their tuition fees become enrollment + APAFA fee, once
	ran, err = seeder.RunOnce(ctx, "go:0017_demo_public_management", func(ctx context.Context) error {
		academic := service.NewAcademicService(postgres.NewAcademicRepository(db), nil, service.NewLiveService(nil, logger), logger)
		staffRepo, teachingRepo := postgres.NewStaffRepository(db), postgres.NewTeachingRepository(db)
		attendance := service.NewAttendanceService(postgres.NewAttendanceRepository(db), teachingRepo, staffRepo, academic)
		assessment := service.NewAssessmentService(postgres.NewAssessmentRepository(db), teachingRepo, attendance, academic)
		financeRepo := postgres.NewFinanceRepository(db)
		n, err := service.SeedDemoPublicManagement(ctx, service.NewFinanceService(financeRepo, assessment), financeRepo)
		logger.Info().Int("payments", n).Msg("demo public institutions seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo public management seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0017_demo_public_management").Msg("seeded")
	}

	// APAFA of the public demos (CEBA and CEBE): meetings held with their acta, the next one convened, the board, once
	ran, err = seeder.RunOnce(ctx, "go:0018_demo_apafa", func(ctx context.Context) error {
		announcements := service.NewAnnouncementService(postgres.NewAnnouncementRepository(db), nil, nil, nil, logger)
		apafa := service.NewApafaService(postgres.NewApafaRepository(db), nil, announcements, nil)
		n, err := service.SeedDemoApafa(ctx, apafa, []string{"demo-eba", "demo-ebe"})
		logger.Info().Int("meetings", n).Msg("demo apafa seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo apafa seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0018_demo_apafa").Msg("seeded")
	}

	// Virtual classroom of the CEBA demo: rooms of the running period published, a library and units with material,
	// once (after the plans and the teaching load, which give each room its teacher)
	ran, err = seeder.RunOnce(ctx, "go:0019_demo_classroom", func(ctx context.Context) error {
		n, err := service.SeedDemoClassroom(ctx, postgres.NewClassroomRepository(db), "demo-eba", time.Now())
		logger.Info().Int("items", n).Msg("demo classroom seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo classroom seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0019_demo_classroom").Msg("seeded")
	}

	// Online assessments of the CEBA demo: a quiz and a task in the first unit of Matemática and Comunicación, once
	ran, err = seeder.RunOnce(ctx, "go:0020_demo_classroom_assessments", func(ctx context.Context) error {
		n, err := service.SeedDemoClassroomAssessments(ctx, postgres.NewClassroomRepository(db), "demo-eba", time.Now())
		logger.Info().Int("assessments", n).Msg("demo classroom assessments seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo classroom assessments seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0020_demo_classroom_assessments").Msg("seeded")
	}

	// Forums of the CEBA demo: a debate with the teacher's pinned welcome in the first unit of the advanced cycle, once
	ran, err = seeder.RunOnce(ctx, "go:0021_demo_classroom_forums", func(ctx context.Context) error {
		n, err := service.SeedDemoClassroomForums(ctx, postgres.NewClassroomRepository(db), "demo-eba")
		logger.Info().Int("forums", n).Msg("demo classroom forums seeded")
		return err
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("demo classroom forums seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0021_demo_classroom_forums").Msg("seeded")
	}

	// Live sessions of the CEBA demo: classes on the platform and on Google Meet, a tutoring and a psychology
	// appointment, once (after the classroom, the tutoring and the psychology data)
	ran, err = seeder.RunOnce(ctx, "go:0022_demo_live", func(ctx context.Context) error { return postgres.SeedDemoLive(ctx, db) })
	if err != nil {
		logger.Fatal().Err(err).Msg("demo live sessions seed failed")
	}
	if ran {
		logger.Info().Str("step", "go:0022_demo_live").Msg("seeded")
	}

}
