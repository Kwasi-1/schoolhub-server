package api

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/api/handlers"
	"github.com/mhilson/scholarhub-backend/internal/api/middleware"
	"github.com/mhilson/scholarhub-backend/internal/api/routes"
	"github.com/mhilson/scholarhub-backend/internal/service/accountant"
	"github.com/mhilson/scholarhub-backend/internal/service/admin"
	"github.com/mhilson/scholarhub-backend/internal/service/announcement"
	"github.com/mhilson/scholarhub-backend/internal/service/attendance"
	"github.com/mhilson/scholarhub-backend/internal/service/auth"
	"github.com/mhilson/scholarhub-backend/internal/service/calendar"
	"github.com/mhilson/scholarhub-backend/internal/service/grading"
	"github.com/mhilson/scholarhub-backend/internal/service/itsupport"
	"github.com/mhilson/scholarhub-backend/internal/service/librarian"
	"github.com/mhilson/scholarhub-backend/internal/service/parent"
	"github.com/mhilson/scholarhub-backend/internal/service/past_questions"
	"github.com/mhilson/scholarhub-backend/internal/service/report_card"
	"github.com/mhilson/scholarhub-backend/internal/service/school"
	"github.com/mhilson/scholarhub-backend/internal/service/secretary"
	"github.com/mhilson/scholarhub-backend/internal/service/student"
	"github.com/mhilson/scholarhub-backend/internal/service/subscription"
	"github.com/mhilson/scholarhub-backend/internal/service/teacher"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

type Server struct {
	config     util.Config
	store      *db.Store
	tokenMaker *util.PasetoMaker
	router     *gin.Engine
}

func NewServer() (*Server, error) {
	config, err := util.LoadConfig()
	if err != nil {
		return nil, err
	}

	connPool, err := pgxpool.New(context.Background(), config.DBSource)
	if err != nil {
		return nil, err
	}

	// Test the connection
	err = connPool.Ping(context.Background())
	if err != nil {
		return nil, err
	}
	log.Println("Connected to database successfully")

	dbStore := db.NewStore(connPool)

	tokenMaker, err := util.NewPasetoMaker(config.TokenSymmetricKey)
	if err != nil {
		return nil, err
	}

	server := &Server{
		config:     config,
		store:      dbStore,
		tokenMaker: tokenMaker,
	}

	server.setupRouter()
	return server, nil
}

func (server *Server) setupRouter() {
	router := gin.Default()

	// CORS middleware
	router.Use(middleware.CORSMiddleware(server.config))

	// Create services
	emailSender := util.NewGmailSender(server.config.SMTPFromName, server.config.SMTPFrom, server.config.SMTPPassword, server.config.SMTPHost, server.config.SMTPPort)
	authService := auth.NewService(server.store, server.tokenMaker, server.config, emailSender)
	adminService := admin.NewService(server.store)
	teacherService := teacher.NewService(server.store)
	studentService := student.NewService(server.store)
	parentService := parent.NewService(server.store)
	announcementService := announcement.NewService(server.store)
	schoolService := school.NewService(server.store)
	secretaryService := secretary.NewService(server.store)
	accountantService := accountant.NewService(server.store)
	itSupportService := itsupport.NewService(server.store)
	librarianService := librarian.NewService(server.store)
	subscriptionService := subscription.NewService(server.store)
	attendanceService := attendance.NewService(server.store)
	gradingService := grading.NewService(server.store)
	reportCardService := report_card.NewService(server.store, gradingService)
	pastQuestionsService := past_questions.NewService(server.store)
	calendarService := calendar.NewService(server.store)

	// Create handlers
	authHandler := handlers.NewAuthHandler(authService)
	adminHandler := handlers.NewAdminHandler(adminService, accountantService)
	teacherHandler := handlers.NewTeacherHandler(teacherService)
	studentHandler := handlers.NewStudentHandler(studentService)
	parentHandler := handlers.NewParentHandler(parentService)
	announcementHandler := handlers.NewAnnouncementHandler(announcementService)
	schoolHandler := handlers.NewSchoolsHandler(schoolService)
	secretaryHandler := handlers.NewSecretaryHandler(secretaryService)
	accountantHandler := handlers.NewAccountantHandler(accountantService)
	itSupportHandler := handlers.NewITSupportHandler(itSupportService)
	librarianHandler := handlers.NewLibrarianHandler(librarianService)
	subscriptionHandler := handlers.NewSubscriptionHandler(subscriptionService)
	attendanceHandler := handlers.NewAttendanceHandler(attendanceService)
	gradingHandler := handlers.NewGradingHandler(gradingService)
	reportCardHandler := handlers.NewReportCardHandler(reportCardService)
	pastQuestionsHandler := handlers.NewPastQuestionsHandler(pastQuestionsService)
	calendarHandler := handlers.NewCalendarHandler(calendarService)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(server.tokenMaker, server.store)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Setup routes with versioning
	v1 := router.Group("/api/v1")
	{
		// Public routes (auth)
		routes.SetupAuthRoutes(v1, authHandler)

		// Common routes
		v1.GET("/auth/password", authMiddleware.AuthUser(), authHandler.UpdatePassword)
		v1.GET("/school/modules", authMiddleware.AuthUser(), adminHandler.FetchSchoolModules)
		v1.GET("/academic-years", authMiddleware.AuthUser(), adminHandler.GetAcademicYears)
		v1.GET("/terms", authMiddleware.AuthUser(), adminHandler.GetTerms)

		// Super Admin routes
		// Super Admin routes
		superAdminGroup := v1.Group("/superadmin")
		superAdminGroup.Use(authMiddleware.AuthUser())

		// Schools: Accessible by super_admin and it_support
		schoolsGroup := superAdminGroup.Group("/schools")
		schoolsGroup.Use(authMiddleware.RequireRoles("super_admin", "it_support"))
		routes.SetupSchoolRoutes(schoolsGroup, schoolHandler)

		// Subscriptions: Accessible only by super_admin
		subscriptionsGroup := superAdminGroup.Group("/subscriptions")
		subscriptionsGroup.Use(authMiddleware.RequireRoles("super_admin"))
		routes.SetupSuperAdminSubscriptionRoutes(subscriptionsGroup, subscriptionHandler)

		// Admin routes
		adminGroup := v1.Group("/admin")
		adminGroup.Use(authMiddleware.AuthUser())
		adminGroup.Use(authMiddleware.RequireRoles("admin", "super_admin"))

		// Subscription routes must be accessible even if expired (for renewal)
		routes.SetupAdminSubscriptionRoutes(adminGroup.Group("/subscriptions"), subscriptionHandler)

		// Protected Admin routes (require active subscription)
		adminGroup.Use(authMiddleware.SubscriptionMiddleware("admin"))
		routes.SetupAdminRoutes(adminGroup, adminHandler)
		routes.SetupAdminAnnouncementRoutes(adminGroup, announcementHandler)

		// Teacher routes
		teacherGroup := v1.Group("/teacher")
		teacherGroup.Use(authMiddleware.AuthUser())
		teacherGroup.Use(authMiddleware.RequireRoles("teacher"))
		teacherGroup.Use(authMiddleware.SubscriptionMiddleware("teacher"))
		routes.SetupTeacherRoutes(teacherGroup, teacherHandler)

		// Student routes
		studentGroup := v1.Group("/student")
		studentGroup.Use(authMiddleware.AuthUser())
		studentGroup.Use(authMiddleware.RequireRoles("student"))
		studentGroup.Use(authMiddleware.SubscriptionMiddleware("student"))
		routes.SetupStudentRoutes(studentGroup, studentHandler)

		// Parent routes
		parentGroup := v1.Group("/parent")
		parentGroup.Use(authMiddleware.AuthUser())
		parentGroup.Use(authMiddleware.RequireRoles("parent"))
		parentGroup.Use(authMiddleware.SubscriptionMiddleware("parent"))
		routes.SetupParentRoutes(parentGroup, parentHandler)

		// Announcement routes (Common - List/View)
		// These are for general access (students, parents, etc.)
		// We create a group just to apply AuthUser middleware, without adding a path segment
		commonAnnouncementGroup := v1.Group("")
		commonAnnouncementGroup.Use(authMiddleware.AuthUser())
		routes.SetupAnnouncementRoutes(commonAnnouncementGroup, announcementHandler)

		// Announcement Management Routes (Admin + Teacher)
		mgmtGroup := v1.Group("")
		mgmtGroup.Use(authMiddleware.AuthUser())
		mgmtGroup.Use(authMiddleware.RequireRoles("admin", "super_admin", "teacher"))
		routes.SetupAdminAnnouncementRoutes(mgmtGroup, announcementHandler)

		// Secretary routes
		secretaryGroup := v1.Group("/secretary")
		secretaryGroup.Use(authMiddleware.AuthUser())
		secretaryGroup.Use(authMiddleware.RequireRoles("secretary", "admin", "super_admin"))
		secretaryGroup.Use(authMiddleware.SubscriptionMiddleware("secretary"))
		routes.SetupSecretaryRoutes(secretaryGroup, secretaryHandler)

		// Accountant routes
		accountantGroup := v1.Group("/accountant")
		accountantGroup.Use(authMiddleware.AuthUser())
		accountantGroup.Use(authMiddleware.RequireRoles("accountant", "admin", "super_admin"))
		accountantGroup.Use(authMiddleware.SubscriptionMiddleware("accountant"))
		routes.SetupAccountantRoutes(accountantGroup, accountantHandler)

		// IT Support routes
		itSupportGroup := v1.Group("/it-support")
		itSupportGroup.Use(authMiddleware.AuthUser())
		itSupportGroup.Use(authMiddleware.RequireRoles("it_support", "admin", "super_admin"))
		routes.SetupITSupportRoutes(itSupportGroup, itSupportHandler)

		// Librarian routes
		librarianGroup := v1.Group("/librarian")
		librarianGroup.Use(authMiddleware.AuthUser())
		librarianGroup.Use(authMiddleware.RequireRoles("librarian", "admin", "super_admin"))
		librarianGroup.Use(authMiddleware.SubscriptionMiddleware("librarian"))
		routes.SetupLibrarianRoutes(librarianGroup, librarianHandler)

		// Library Read-Only Routes (shared across roles - gated by librarian module)
		libraryGroup := v1.Group("/library")
		libraryGroup.Use(authMiddleware.AuthUser())
		libraryGroup.Use(authMiddleware.RequireRoles("student", "teacher", "parent", "admin", "super_admin", "librarian"))
		libraryGroup.Use(authMiddleware.SubscriptionMiddleware("librarian"))
		routes.SetupSharedLibraryRoutes(libraryGroup, librarianHandler)

		// Attendance routes (Shared across roles with module gating)
		attendanceGroup := v1.Group("/attendance")
		attendanceGroup.Use(authMiddleware.AuthUser())
		attendanceGroup.Use(authMiddleware.RequireRoles("teacher", "student", "parent", "admin", "super_admin"))
		attendanceGroup.Use(authMiddleware.SubscriptionMiddleware("attendance"))
		routes.SetupAttendanceRoutes(attendanceGroup, attendanceHandler)

		// Grading & Report Cards
		gradingGroup := v1.Group("/admin/grading")
		gradingGroup.Use(authMiddleware.AuthUser())
		gradingGroup.Use(authMiddleware.SubscriptionMiddleware("report_cards"))
		routes.SetupGradingRoutes(gradingGroup, gradingHandler, authMiddleware)

		reportCardGroup := v1.Group("/admin/report-cards")
		reportCardGroup.Use(authMiddleware.AuthUser())
		reportCardGroup.Use(authMiddleware.SubscriptionMiddleware("report_cards"))
		routes.SetupReportCardRoutes(reportCardGroup, reportCardHandler, authMiddleware)

		// Past Questions Routes
		routes.SetupPastQuestionRoutes(v1, pastQuestionsHandler, authMiddleware)

		// Calendar Routes (Common)
		calendarGroup := v1.Group("/calendar")
		calendarGroup.Use(authMiddleware.AuthUser())
		routes.SetupCalendarRoutes(calendarGroup, calendarHandler)
	}

	server.router = router
}

func (server *Server) Start(address string) error {
	log.Printf("Starting server on %s", address)
	return server.router.Run(address)
}
