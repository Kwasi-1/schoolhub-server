package admin

import "github.com/google/uuid"

// ==================== Dashboard ====================

type DashboardResponse struct {
	RecentUsers      []RecentUser `json:"recent_users"`
	TotalStudents    int64        `json:"total_students"`
	TotalTeachers    int64        `json:"total_teachers"`
	TotalClasses     int64        `json:"total_classes"`
	TotalAssignments int64        `json:"total_assignments"`
}

type RecentUser struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	UpdatedAt string    `json:"updated_at"`
}

// ==================== User Management ====================

type CreateUserRequest struct {
	FirstName        string   `json:"first_name" binding:"required"`
	LastName         string   `json:"last_name" binding:"required"`
	Email            string   `json:"email" binding:"required,email"`
	Gender           string   `json:"gender" binding:"required"`
	Role             string   `json:"role" binding:"required"`
	Phone            []string `json:"phone" binding:"required"`
	Status           string   `json:"status"`
	ID               string   `json:"id"`                // Custom ID for students
	ClassID          string   `json:"class_id"`          // For students
	AssignedSubjects []string `json:"assigned_subjects"` // For teachers
	LinkedStudents   []string `json:"linked_students"`   // For parents
	Relationship     string   `json:"relationship"`      // For parents
	SchoolID         string   `json:"school_id"`
}

type UpdateUserRequest struct {
	FirstName        string   `json:"first_name"`
	LastName         string   `json:"last_name"`
	Email            string   `json:"email"`
	Gender           string   `json:"gender"`
	Status           string   `json:"status"`
	Phone            []string `json:"phone"`
	Password         string   `json:"password"`
	ClassID          string   `json:"class_id"`
	AssignedSubjects []string `json:"assigned_subjects"`
	LinkedStudents   []string `json:"linked_students"`
	Relationship     string   `json:"relationship"`
}

type DeleteUserRequest struct {
	UserID string `json:"userId" binding:"required"`
}

type UserResponse struct {
	ID               uuid.UUID   `json:"id"`
	FirstName        string      `json:"first_name"`
	LastName         string      `json:"last_name"`
	Email            *string     `json:"email"`
	Role             string      `json:"role"`
	Gender           string      `json:"gender"`
	Status           string      `json:"status"`
	Phone            []string    `json:"phone"`
	CustomID         *string     `json:"custom_id,omitempty"`
	ClassID          *uuid.UUID  `json:"class_id,omitempty"`
	AssignedSubjects []uuid.UUID `json:"assigned_subjects,omitempty"`
	LinkedStudents   []uuid.UUID `json:"linked_students,omitempty"`
	Relationship     *string     `json:"relationship,omitempty"`
}

// ==================== Class Management ====================

type CreateClassRequest struct {
	Code      string    `json:"code" binding:"required"`
	Name      string    `json:"name"`
	Prefix    string    `json:"prefix" binding:"required"`
	Level     string    `json:"level" binding:"required"`
	Grade     string    `json:"grade" binding:"required"`
	TeacherID string    `json:"teacherId"`
	TermID    string    `json:"term_id"`
	TermName  string    `json:"term_name"`
	SchoolID  uuid.UUID `json:"-"` // Not from JSON, from context
}

type ClassInstanceResponse struct {
	ID           uuid.UUID `json:"id"`
	CustomName   *string   `json:"custom_name"`
	Code         string    `json:"code"`
	Name         *string   `json:"name"`
	Level        string    `json:"level"`
	Grade        string    `json:"grade"`
	Prefix       string    `json:"prefix"`
	TermName     string    `json:"term_name"`
	AcademicYear string    `json:"academic_year"`
	StudentCount int64     `json:"student_count"`
	CourseCount  int64     `json:"course_count"`
}

type ClassResponse struct {
	ID     uuid.UUID `json:"id"`
	Code   string    `json:"code"`
	Name   *string   `json:"name"`
	Level  string    `json:"level"`
	Grade  string    `json:"grade"`
	Prefix string    `json:"prefix"`
}

type StudentInClassResponse struct {
	ID   uuid.UUID              `json:"id"`
	Info map[string]interface{} `json:"info"`
}

type OpenClassInstanceRequest struct {
	ClassID      string `json:"class_id" binding:"required"`
	TermID       string `json:"term_id" binding:"required"`
	InstructorID string `json:"instructor_id"`
	CustomName   string `json:"custom_name"`
}

// ==================== Teacher Management ====================

type AssignInstructorRequest struct {
	TeacherID string `json:"teacher_id" binding:"required"`
	ClassID   string `json:"class_id" binding:"required"`
}

type TeacherResponse struct {
	ID   uuid.UUID              `json:"id"`
	Info map[string]interface{} `json:"info"`
}

type TeacherInfoResponse struct {
	ID       uuid.UUID              `json:"id"`
	Info     map[string]interface{} `json:"info"`
	Subjects interface{}            `json:"subjects"`
}

// ==================== Student Management ====================

type AssignStudentsRequest struct {
	StudentIDs []string `json:"student_ids" binding:"required"`
	ClassID    string   `json:"class_id" binding:"required"`
}

type StudentInfoResponse struct {
	ID        uuid.UUID     `json:"_id"`
	FirstName string        `json:"first_name"`
	LastName  string        `json:"last_name"`
	Email     *string       `json:"email"`
	UserID    uuid.UUID     `json:"user_id"`
	Records   []interface{} `json:"records"`
}

// ==================== Subject Management ====================

type AddSubjectRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	ClassID     string `json:"class_id" binding:"required"`
	TeacherID   string `json:"teacher_id"`
}

type UpdateSubjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	TeacherID   string `json:"teacher_id"`
}

type SubjectResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	ClassName   *string   `json:"class_name"`
	ClassPrefix string    `json:"class_prefix"`
}

// ==================== Academic Year & Term Management ====================

type CreateAcademicYearRequest struct {
	Name      string `json:"name" binding:"required"`
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
}

type CreateTermRequest struct {
	Name           string `json:"name" binding:"required"`
	StartDate      string `json:"start_date" binding:"required"`
	EndDate        string `json:"end_date" binding:"required"`
	AcademicYearID string `json:"academic_year_id" binding:"required"`
}

// ==================== Guardian Management ====================

type CreateGuardianRequest struct {
	FirstName string   `json:"first_name" binding:"required"`
	LastName  string   `json:"last_name" binding:"required"`
	Email     string   `json:"email" binding:"required,email"`
	Phone     []string `json:"phone" binding:"required"`
	Gender    string   `json:"gender" binding:"required"`
	Password  string   `json:"password"`
}

type LinkGuardianStudentRequest struct {
	GuardianID string `json:"guardian_id" binding:"required"`
	StudentID  string `json:"student_id" binding:"required"`
}

// ==================== Activity Management ====================

type CreateActivityRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}

// ==================== Grades ====================

type GetSubjectGradesRequest struct {
	SubjectID string `json:"subjectId" binding:"required"`
	ClassID   string `json:"classId" binding:"required"`
}

type GradesResponse struct {
	Records       []interface{} `json:"records"`
	TotalStudents int64         `json:"total_students"`
	TotalSubjects int64         `json:"total_subjects"`
}

// ==================== Automatic Promotion ====================

type PromotionData struct {
	Prefix     string `json:"prefix"`
	Level      string `json:"level"`
	Grade      string `json:"grade"`
	CustomName string `json:"custom_name"`
}

type AutomaticPromotionRequest struct {
	Data         []PromotionData `json:"data" binding:"required"`
	TargetTermID string          `json:"target_term_id"`
}

// ==================== Reports ====================

type SystemOverviewStats struct {
	TotalStudents       int64               `json:"total_students"`
	TotalTeachers       int64               `json:"total_teachers"`
	TotalCourses        int64               `json:"total_courses"`
	ActiveClasses       int64               `json:"active_classes"` // Keeping for compat/internal, but UI might use Parents
	TotalParents        int64               `json:"total_parents"`
	AverageAttendance   float64             `json:"average_attendance"`
	AveragePerformance  float64             `json:"average_performance"`
	EngagementScore     float64             `json:"engagement_score"`
	RetentionRate       float64             `json:"retention_rate"`
	StudentGrowthRate   float64             `json:"student_growth_rate"`
	PerformanceGrowth   float64             `json:"performance_growth"`
	CompletionGrowth    float64             `json:"completion_growth"`
	ActiveCoursesGrowth float64             `json:"active_courses_growth"`
	GradeDistribution   []GradeDistribution `json:"grade_distribution"`
}

type GradeDistribution struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type AdminStudentReportItem struct {
	ID             uuid.UUID `json:"id"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	Class          string    `json:"class"`
	AveragePercent float64   `json:"average_percent"`
	Attendance     string    `json:"attendance"`
	Status         string    `json:"status"` // "At Risk", "On Track", "Excellent"
	AssignmentsDue int       `json:"assignments_due"`
}

type AdminStudentDetailReport struct {
	Student            AdminStudentReportItem    `json:"student"`
	SubjectPerformance []AdminSubjectPerformance `json:"subject_performance"`
	RecentActivity     []AdminRecentActivityItem `json:"recent_activity"`
}

type AdminRecentActivityItem struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Type      string    `json:"type"` // "assignment" or "quiz"
	Subject   string    `json:"subject"`
	Score     *float64  `json:"score"`
	MaxScore  float64   `json:"max_score"`
	Status    string    `json:"status"`
	Submitted string    `json:"submitted_at"`
}

type AdminSubjectPerformance struct {
	SubjectID      uuid.UUID `json:"subject_id"`
	SubjectName    string    `json:"subject_name"`
	Teacher        string    `json:"teacher"`
	Grade          float64   `json:"grade"`
	Assignments    int       `json:"assignments"`
	Quizzes        int       `json:"quizzes"`
	CompletionRate float64   `json:"completion_rate"`
}

type AdminSubjectDetailResponse struct {
	SubjectName string        `json:"subject_name"`
	Teacher     string        `json:"teacher"`
	Records     []interface{} `json:"records"`
}

type AdminTeacherReportItem struct {
	ID                 uuid.UUID `json:"id"`
	FirstName          string    `json:"first_name"`
	LastName           string    `json:"last_name"`
	Department         *string   `json:"department"`
	SubjectCount       int       `json:"subject_count"`
	AssignmentsCreated int       `json:"assignments_created"`
	QuizzesCreated     int       `json:"quizzes_created"`
	Status             string    `json:"status"`
}

type EngagementMetrics struct {
	TimePoints []string              `json:"time_points"`
	Data       []EngagementDataPoint `json:"data"`
}

type EngagementDataPoint struct {
	Name  string `json:"name"` // "Students" or "Teachers"
	Value []int  `json:"data"` // Array of values corresponding to TimePoints
}
type FeeStructureResponse struct {
	ID               uuid.UUID  `json:"id"`
	Name             string     `json:"name"`
	Amount           float64    `json:"amount"`
	Description      *string    `json:"description"`
	Type             string     `json:"type"`
	ClassID          *uuid.UUID `json:"class_id,omitempty"`
	ClassName        *string    `json:"class_name,omitempty"`
	ClassCode        *string    `json:"class_code,omitempty"`
	AcademicYearID   uuid.UUID  `json:"academic_year_id"`
	AcademicYearName string     `json:"academic_year_name"`
	TermID           uuid.UUID  `json:"term_id"`
	TermName         string     `json:"term_name"`
	Status           string     `json:"status"`
	CreatedAt        string     `json:"created_at"`
}

type FeeAdjustmentRequestResponse struct {
	ID                 uuid.UUID  `json:"id"`
	StudentID          uuid.UUID  `json:"student_id"`
	StudentFirstName   string     `json:"student_first_name"`
	StudentLastName    string     `json:"student_last_name"`
	StudentCustomID    *string    `json:"student_custom_id"`
	FeeStructureID     uuid.UUID  `json:"fee_structure_id"`
	FeeName            string     `json:"fee_name"`
	RequesterID        uuid.UUID  `json:"requester_id"`
	RequesterFirstName string     `json:"requester_first_name"`
	RequesterLastName  string     `json:"requester_last_name"`
	ApproverID         *uuid.UUID `json:"approver_id,omitempty"`
	ApproverFirstName  *string    `json:"approver_first_name,omitempty"`
	ApproverLastName   *string    `json:"approver_last_name,omitempty"`
	AdjustmentType     string     `json:"adjustment_type"`
	Amount             float64    `json:"amount"`
	Notes              *string    `json:"notes"`
	Status             string     `json:"status"`
	CreatedAt          string     `json:"created_at"`
}

// ==================== Attendance Settings ====================

type AttendanceSettings struct {
	Mode string `json:"mode"` // "subject" or "general"
}

type UpdateAttendanceSettingsRequest struct {
	Mode string `json:"mode" binding:"required,oneof=subject general"`
}
