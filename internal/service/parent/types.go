package parent

import (
	"github.com/google/uuid"
)

type ChildSummary struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Grade        string    `json:"grade"`
	School       string    `json:"school"`
	Avatar       string    `json:"avatar"`
	Relationship *string   `json:"relationship"`
	Age          int       `json:"age"` // Calculated from DOB if available, or mock
}

type ParentDashboardStats struct {
	ChildrenCount int     `json:"children_count"`
	AvgGPA        float64 `json:"avg_gpa"`
	Messages      int     `json:"messages"`
	Events        int     `json:"events"`
}

type AnnouncementItem struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Date    string `json:"date"`
	Author  string `json:"author"`
}

type DashboardResponse struct {
	Stats         ParentDashboardStats `json:"stats"`
	Announcements []AnnouncementItem   `json:"announcements"`
	// RecentActivity could be added here
}

type ChildOverviewResponse struct {
	Child            ChildSummary          `json:"child"`
	GPA              float64               `json:"gpa"`
	AveragePercent   float64               `json:"average_percent"`
	Attendance       float64               `json:"attendance"`
	AttendanceCounts AttendanceCounts      `json:"attendance_counts"`
	Assignments      AssignmentStats       `json:"assignments"`
	Quizzes          QuizStats             `json:"quizzes"`
	UpcomingTest     int                   `json:"upcoming_tests"`
	Activities       []RecentActivity      `json:"recent_activities"`
	Courses          []ChildCourseProgress `json:"courses"`
}

type AttendanceCounts struct {
	Present int `json:"present"`
	Absent  int `json:"absent"`
	Late    int `json:"late"`
	Excused int `json:"excused"`
}

type QuizStats struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
}

type AssignmentStats struct {
	Completed int `json:"completed"`
	Total     int `json:"total"`
}

type RecentActivity struct {
	Type   string  `json:"type"`   // "Assignment Submitted", "Quiz Completed"
	Course string  `json:"course"` // Subject Name
	Date   string  `json:"date"`
	Score  *string `json:"score"` // "95%" or null
}

type ChildCourseProgress struct {
	ID         uuid.UUID `json:"id"` // Subject ID
	Name       string    `json:"name"`
	Instructor string    `json:"instructor"`
	Progress   int       `json:"progress"` // %
}

type ParentChildrenListResponse struct {
	Children []ChildSummary `json:"children"`
}

// Grades
type RecordFilters struct {
	Status    string
	SubjectID uuid.UUID
	Search    string
}

type GetChildRecordsResponse struct {
	Records  []ChildGradeRecord  `json:"records"`
	Subjects []SubjectSimpleInfo `json:"subjects"`
}

type ChildGradeRecord struct {
	ID        uuid.UUID         `json:"id"`
	Source    GradeSource       `json:"source"`
	Subject   SubjectSimpleInfo `json:"subject"`
	Scores    []float64         `json:"scores"`
	MaxScore  float64           `json:"max_score"`
	Status    string            `json:"status"`
	UpdatedAt string            `json:"updated_at"`
	Feedback  string            `json:"feedback,omitempty"`
}

type GradeSource struct {
	ID    uuid.UUID `json:"_id"`
	Title string    `json:"title"`
	Type  string    `json:"type"`
}

type SubjectSimpleInfo struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// Fees
type ChildFeesResponse struct {
	OutstandingFees []StudentFeeItem       `json:"outstanding_fees"`
	PaymentHistory  []ParentPaymentItem    `json:"payment_history"`
	Adjustments     []ParentAdjustmentItem `json:"adjustments"`
	Summary         ChildFeeSummary        `json:"summary"`
}

type StudentFeeItem struct {
	ID          uuid.UUID `json:"id"`
	FeeName     string    `json:"fee_name"`
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
}

type ParentPaymentItem struct {
	ID              uuid.UUID `json:"id"`
	Amount          float64   `json:"amount"`
	Method          string    `json:"method"`
	Reference       string    `json:"reference"`
	Status          string    `json:"status"`
	TransactionDate string    `json:"transaction_date"`
}

type ParentAdjustmentItem struct {
	ID             uuid.UUID `json:"id"`
	FeeName        string    `json:"fee_name"`
	AdjustmentType string    `json:"adjustment_type"`
	Amount         float64   `json:"amount"`
	Status         string    `json:"status"`
	CreatedAt      string    `json:"created_at"`
}

type ChildFeeSummary struct {
	TotalFees        float64 `json:"total_fees"`
	TotalOutstanding float64 `json:"total_outstanding"`
	TotalPaid        float64 `json:"total_paid"`
	Currency         string  `json:"currency"`
}
