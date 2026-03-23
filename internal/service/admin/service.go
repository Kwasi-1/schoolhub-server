package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

var (
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrUserNotFound         = errors.New("user not found")
	ErrClassNotFound        = errors.New("class not found")
	ErrTeacherNotFound      = errors.New("teacher not found")
	ErrStudentNotFound      = errors.New("student not found")
	ErrInvalidRole          = errors.New("invalid role")
	ErrClassAlreadyOpen     = errors.New("class already open for this term")
	ErrEmailAlreadyExists   = errors.New("email already exists")
	ErrCannotRemoveStudent  = errors.New("cannot remove student from class (schema requirement)")
	ErrAcademicYearNotFound = errors.New("academic year not found")
	ErrTermNotFound         = errors.New("term not found")
)

type Service struct {
	store *db.Store
}

func NewService(store *db.Store) *Service {
	return &Service{
		store: store,
	}
}

// ==================== Dashboard ====================

func (s *Service) FetchDashboardInfo(ctx context.Context) (*DashboardResponse, error) {
	recentUsers, err := s.store.GetRecentUsers(ctx, 5)
	if err != nil {
		return nil, err
	}

	studentCount, _ := s.store.CountStudents(ctx)
	teacherCount, _ := s.store.CountTeachers(ctx)
	classCount, _ := s.store.CountClassInstances(ctx)
	assignmentCount, _ := s.store.CountAssignments(ctx)

	users := make([]RecentUser, len(recentUsers))
	for i, u := range recentUsers {
		users[i] = RecentUser{
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Role:      interfaceToString(u.Role),
			UpdatedAt: u.UpdatedAt.Time.Format(time.RFC3339),
		}
	}

	return &DashboardResponse{
		RecentUsers:      users,
		TotalStudents:    studentCount,
		TotalTeachers:    teacherCount,
		TotalClasses:     classCount,
		TotalAssignments: assignmentCount,
	}, nil
}

// ==================== User Management ====================

func (s *Service) CreateUser(ctx context.Context, req CreateUserRequest, creatorSchoolID uuid.NullUUID) error {
	return s.createUserWithQuerier(ctx, s.store, req, creatorSchoolID)
}

func (s *Service) createUserWithQuerier(ctx context.Context, q db.Querier, req CreateUserRequest, creatorSchoolID uuid.NullUUID) error {
	role := strings.ToLower(req.Role)
	if role == "superadmin" {
		role = "super_admin"
	}

	email := strings.ToLower(req.Email)
	existingUser, _ := q.GetUserByEmail(ctx, &email)
	if existingUser.ID != uuid.Nil {
		return ErrUserAlreadyExists
	}

	// Generate password
	var password string
	if role == "student" {
		password = "password"
	} else {
		phoneDigits := ""
		if len(req.Phone) > 0 && len(req.Phone[0]) >= 2 {
			phoneDigits = req.Phone[0][len(req.Phone[0])-2:]
		}
		password = req.LastName + "?" + phoneDigits
	}

	hashedPassword, err := util.HashPassword(password)
	if err != nil {
		return err
	}

	status := "pending"
	if req.Status != "" {
		status = req.Status
	}

	var customID *string
	if req.ID != "" {
		customID = &req.ID
	}

	var schoolID uuid.UUID
	if role != "super_admin" {
		if req.SchoolID != "" {
			// Explicit school ID provided (e.g. by super admin)
			var err error
			schoolID, err = uuid.Parse(req.SchoolID)
			if err != nil {
				return errors.New("invalid school ID")
			}
		} else if creatorSchoolID.Valid {
			// Use creator's school ID
			schoolID = creatorSchoolID.UUID
		} else {
			return errors.New("school ID is required for this role")
		}

		// Validate module access for the role
		// Mapping role to module name (they match in our system)
		moduleName := role
		if role == "admin" {
			// Admins are usually always allowed if the "admin" module is active
		}

		// Check active subscription items
		sub, err := q.GetActiveSubscriptionBySchool(ctx, schoolID)
		if err != nil {
			return errors.New("school does not have an active subscription")
		}

		items, _ := q.GetSubscriptionItems(ctx, sub.ID)
		isSubscribed := false
		for _, item := range items {
			if item.ItemName == moduleName {
				isSubscribed = true
				break
			}
		}

		if !isSubscribed {
			return fmt.Errorf("school does not have an active subscription for the %s module", moduleName)
		}

		hasAccess, err := q.CheckSchoolModuleAccess(ctx, db.CheckSchoolModuleAccessParams{
			SchoolID:   schoolID,
			ModuleName: moduleName,
		})
		if err != nil {
			return err
		}
		if !hasAccess {
			return fmt.Errorf("school has not enabled the %s module", moduleName)
		}

	} else if req.SchoolID != "" {
		// Optional for super admin to be associated with a school
		var err error
		schoolID, err = uuid.Parse(req.SchoolID)
		if err != nil {
			return errors.New("invalid school ID")
		}
	}

	newUser, err := q.CreateUser(ctx, db.CreateUserParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     &email,
		Gender:    req.Gender,
		Role:      role,
		Password:  hashedPassword,
		Status:    db.NullStatusType{StatusType: db.StatusType(status), Valid: true},
		Phone:     req.Phone,
		CustomID:  customID,
		SchoolID:  pgtype.UUID{Bytes: schoolID, Valid: schoolID != uuid.Nil},
	})
	if err != nil {
		return err
	}

	switch role {
	case "student":
		if req.ClassID == "" {
			return errors.New("class ID required for student")
		}
		classInstanceID, err := uuid.Parse(req.ClassID)
		if err != nil {
			return err
		}
		_, err = q.CreateStudent(ctx, db.CreateStudentParams{
			UserID:          newUser.ID,
			ClassInstanceID: classInstanceID,
		})
		if err != nil {
			q.DeleteUser(ctx, newUser.ID)
			return err
		}

	case "parent":
		guardian, err := q.CreateGuardian(ctx, newUser.ID)
		if err != nil {
			q.DeleteUser(ctx, newUser.ID)
			return err
		}

		if len(req.LinkedStudents) > 0 {
			for _, studentIDStr := range req.LinkedStudents {
				fmt.Printf("Linking student ID: %s to guardian %s\n", studentIDStr, guardian.ID)

				// Assuming frontend sends UserID of the student
				studentUserID, err := uuid.Parse(studentIDStr)
				if err != nil {
					fmt.Printf("Error parsing UUID %s: %v\n", studentIDStr, err)
					continue
				}

				// Lookup Student Record by UserID
				student, err := q.GetStudentByUserID(ctx, studentUserID)
				if err != nil {
					fmt.Printf("Student record not found for UserID %s: %v\n", studentUserID, err)
					continue
				}

				// Link
				err = q.LinkGuardianStudent(ctx, db.LinkGuardianStudentParams{
					GuardianID:   guardian.ID,
					StudentID:    student.ID,
					Relationship: &req.Relationship,
				})
				if err != nil {
					fmt.Printf("Error linking guardian %s to student %s: %v\n", guardian.ID, student.ID, err)
				} else {
					fmt.Printf("Successfully linked guardian %s to student %s\n", guardian.ID, student.ID)
				}
			}
		}

	case "teacher":
		teacher, err := q.CreateTeacher(ctx, newUser.ID)
		if err != nil {
			q.DeleteUser(ctx, newUser.ID)
			return err
		}

		if len(req.AssignedSubjects) > 0 {
			for _, subjectIDStr := range req.AssignedSubjects {
				subjectID, err := uuid.Parse(subjectIDStr)
				if err != nil {
					continue
				}
				teacherID := pgtype.UUID{Bytes: teacher.ID, Valid: true}
				q.AssignTeacherToSubject(ctx, db.AssignTeacherToSubjectParams{
					ID:        subjectID,
					TeacherID: teacherID,
				})
			}
		}

	case "accountant":
		_, err = q.CreateAccountant(ctx, newUser.ID)
		if err != nil {
			q.DeleteUser(ctx, newUser.ID)
			return err
		}

	case "it_support":
		_, err = q.CreateITSupportStaff(ctx, newUser.ID)
		if err != nil {
			q.DeleteUser(ctx, newUser.ID)
			return err
		}

	case "secretary":
		_, err = q.CreateSecretary(ctx, newUser.ID)
		if err != nil {
			q.DeleteUser(ctx, newUser.ID)
			return err
		}

	case "admin", "super_admin", "librarian":
		// No extra profile needed (or librarian doesn't have one yet)

	default:
		q.DeleteUser(ctx, newUser.ID)
		return ErrInvalidRole
	}

	return nil
}

func (s *Service) BulkCreateUsers(ctx context.Context, requests []CreateUserRequest, creatorSchoolID uuid.NullUUID) error {
	return s.store.ExecTx(ctx, func(q *db.Queries) error {
		for _, req := range requests {
			err := s.createUserWithQuerier(ctx, q, req, creatorSchoolID)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) FetchSchoolModules(ctx context.Context, schoolID uuid.UUID) ([]db.SchoolModule, error) {
	modules, err := s.store.GetSchoolModules(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	// Get active subscription to filter enabled modules
	sub, err := s.store.GetActiveSubscriptionBySchool(ctx, schoolID)
	if err != nil {
		// If no active subscription, return empty list (since system is strictly subscription-based)
		return []db.SchoolModule{}, nil
	}

	items, _ := s.store.GetSubscriptionItems(ctx, sub.ID)

	return util.FilterModulesBySubscription(modules, items), nil
}

func (s *Service) GetAllUsers(ctx context.Context, excludeUserID uuid.UUID, schoolID uuid.NullUUID) ([]UserResponse, error) {
	var users []db.User
	var err error

	if schoolID.Valid {
		users, err = s.store.ListUsersBySchool(ctx, pgtype.UUID{Bytes: schoolID.UUID, Valid: true})
	} else {
		users, err = s.store.ListUsers(ctx)
	}

	if err != nil {
		return nil, err
	}

	result := make([]UserResponse, 0)
	for _, u := range users {
		if u.ID == excludeUserID {
			continue
		}
		result = append(result, UserResponse{
			ID:        u.ID,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Email:     u.Email,
			Role:      interfaceToString(u.Role),
			Gender:    interfaceToString(u.Gender),
			Status:    interfaceToString(u.Status),
			Phone:     u.Phone,
		})
	}

	return result, nil
}

func (s *Service) GetUserByID(ctx context.Context, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	res := &UserResponse{
		ID:        user.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Role:      interfaceToString(user.Role),
		Gender:    interfaceToString(user.Gender),
		Status:    interfaceToString(user.Status),
		Phone:     user.Phone,
		CustomID:  user.CustomID,
	}

	role := interfaceToString(user.Role)
	switch role {
	case "student":
		student, err := s.store.GetStudentByUserID(ctx, user.ID)
		if err == nil {
			classID := student.ClassInstanceID
			res.ClassID = &classID
		}
	case "teacher":
		teacher, err := s.store.GetTeacherByUserID(ctx, user.ID)
		if err == nil {
			subjects, err := s.store.ListSubjectsByTeacher(ctx, pgtype.UUID{Bytes: teacher.ID, Valid: true})
			if err == nil {
				subjectIDs := make([]uuid.UUID, len(subjects))
				for i, sub := range subjects {
					subjectIDs[i] = sub.ID
				}
				res.AssignedSubjects = subjectIDs
			}
		}
	case "parent":
		guardian, err := s.store.GetGuardianByUserID(ctx, user.ID)
		if err == nil {
			students, err := s.store.ListStudentsByGuardian(ctx, guardian.ID)
			if err == nil {
				studentIDs := make([]uuid.UUID, len(students))
				for i, st := range students {
					studentIDs[i] = st.StudentID
					if i == 0 {
						res.Relationship = st.Relationship
					}
				}
				res.LinkedStudents = studentIDs
			}
		}
	}

	return res, nil
}

func (s *Service) UpdateUser(ctx context.Context, userID uuid.UUID, req UpdateUserRequest) error {
	if req.Password != "" {
		hashedPassword, err := util.HashPassword(req.Password)
		if err != nil {
			return err
		}
		_, err = s.store.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
			ID:       userID,
			Password: hashedPassword,
		})
		if err != nil {
			return err
		}
	}

	email := strings.ToLower(req.Email)
	var gender db.NullGenderType
	if req.Gender != "" {
		gender = db.NullGenderType{GenderType: db.GenderType(req.Gender), Valid: true}
	}
	var status db.NullStatusType
	if req.Status != "" {
		status = db.NullStatusType{StatusType: db.StatusType(req.Status), Valid: true}
	}

	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	_, err = s.store.UpdateUser(ctx, db.UpdateUserParams{
		ID:        userID,
		FirstName: &req.FirstName,
		LastName:  &req.LastName,
		Email:     &email,
		Gender:    gender,
		Status:    status,
		Phone:     req.Phone,
	})
	if err != nil {
		return err
	}

	role := interfaceToString(user.Role)
	switch role {
	case "student":
		if req.ClassID != "" {
			classID, err := uuid.Parse(req.ClassID)
			if err == nil {
				student, err := s.store.GetStudentByUserID(ctx, userID)
				if err == nil {
					s.store.UpdateStudentClassInstance(ctx, db.UpdateStudentClassInstanceParams{
						ID:              student.ID,
						ClassInstanceID: classID,
					})
				}
			}
		}
	case "teacher":
		teacher, err := s.store.GetTeacherByUserID(ctx, userID)
		if err == nil {
			// Unassign all current subjects
			currentSubjects, err := s.store.ListSubjectsByTeacher(ctx, pgtype.UUID{Bytes: teacher.ID, Valid: true})
			if err == nil {
				for _, sub := range currentSubjects {
					s.store.AssignTeacherToSubject(ctx, db.AssignTeacherToSubjectParams{
						ID:        sub.ID,
						TeacherID: pgtype.UUID{Valid: false},
					})
				}
			}
			// Assign new subjects
			for _, subIDStr := range req.AssignedSubjects {
				subID, err := uuid.Parse(subIDStr)
				if err == nil {
					s.store.AssignTeacherToSubject(ctx, db.AssignTeacherToSubjectParams{
						ID:        subID,
						TeacherID: pgtype.UUID{Bytes: teacher.ID, Valid: true},
					})
				}
			}
		}
	case "parent":
		guardian, err := s.store.GetGuardianByUserID(ctx, userID)
		if err == nil {
			// Unlink all current students
			currentStudents, err := s.store.ListStudentsByGuardian(ctx, guardian.ID)
			if err == nil {
				for _, st := range currentStudents {
					s.store.UnlinkGuardianStudent(ctx, db.UnlinkGuardianStudentParams{
						GuardianID: guardian.ID,
						StudentID:  st.StudentID,
					})
				}
			}
			// Link new students
			for _, stIDStr := range req.LinkedStudents {
				stID, err := uuid.Parse(stIDStr)
				if err == nil {
					// stID is likely the student's UserID from the frontend
					student, err := s.store.GetStudentByUserID(ctx, stID)
					if err == nil {
						s.store.LinkGuardianStudent(ctx, db.LinkGuardianStudentParams{
							GuardianID:   guardian.ID,
							StudentID:    student.ID,
							Relationship: &req.Relationship,
						})
					}
				}
			}
		}
	}

	return nil
}

func (s *Service) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	_, err := s.store.DeleteUser(ctx, userID)
	return err
}

// ==================== Class Management ====================

func (s *Service) CreateClass(ctx context.Context, req CreateClassRequest) (*db.Class, error) {
	existingClass, _ := s.store.GetClassByCode(ctx, req.Code)
	var rigidClass db.Class

	if existingClass.ID == uuid.Nil {
		name := req.Name
		if name == "" {
			name = req.Prefix + " " + req.Level + " " + req.Grade
		}
		var err error
		rigidClass, err = s.store.CreateClass(ctx, db.CreateClassParams{
			Code:     req.Code,
			Name:     &name,
			Prefix:   req.Prefix,
			Level:    req.Level,
			Grade:    req.Grade,
			SchoolID: pgtype.UUID{Bytes: req.SchoolID, Valid: req.SchoolID != uuid.Nil},
		})
		if err != nil {
			return nil, err
		}
	} else {
		rigidClass = existingClass
	}

	if req.TeacherID != "" && req.TermID != "" {
		termID, err := uuid.Parse(req.TermID)
		if err != nil {
			return &rigidClass, nil
		}

		teacherID, err := uuid.Parse(req.TeacherID)
		if err != nil {
			return &rigidClass, nil
		}

		instructorID := pgtype.UUID{Bytes: teacherID, Valid: true}
		customName := rigidClass.Name
		if req.TermName != "" {
			n := *rigidClass.Name + " - " + req.TermName
			customName = &n
		}

		s.store.CreateClassInstance(ctx, db.CreateClassInstanceParams{
			ClassID:      rigidClass.ID,
			TermID:       termID,
			InstructorID: instructorID,
			CustomName:   customName,
		})
	}

	return &rigidClass, nil
}

func (s *Service) GetAllClassInstances(ctx context.Context) ([]ClassInstanceResponse, error) {
	classes, err := s.store.ListClassInstancesWithDetails(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ClassInstanceResponse, len(classes))
	for i, cl := range classes {
		result[i] = ClassInstanceResponse{
			ID:           cl.ID,
			CustomName:   cl.CustomName,
			Code:         cl.ClassCode,
			Name:         cl.ClassName,
			Level:        cl.Level,
			Grade:        cl.Grade,
			Prefix:       cl.Prefix,
			TermName:     cl.TermName,
			AcademicYear: cl.AcademicYearName,
			StudentCount: cl.StudentCount,
			CourseCount:  cl.SubjectCount,
		}
	}

	return result, nil
}

func (s *Service) GetAllClasses(ctx context.Context) ([]ClassResponse, error) {
	classes, err := s.store.ListClasses(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ClassResponse, len(classes))
	for i, cl := range classes {
		result[i] = ClassResponse{
			ID:     cl.ID,
			Code:   cl.Code,
			Name:   cl.Name,
			Level:  cl.Level,
			Grade:  cl.Grade,
			Prefix: cl.Prefix,
		}
	}

	return result, nil
}

func (s *Service) GetClassStudents(ctx context.Context, classID uuid.UUID) ([]StudentInClassResponse, error) {
	students, err := s.store.ListStudentsWithUsersByClassInstance(ctx, classID)
	if err != nil {
		return nil, err
	}

	result := make([]StudentInClassResponse, len(students))
	for i, st := range students {
		result[i] = StudentInClassResponse{
			ID: st.StudentID,
			Info: map[string]interface{}{
				"first_name": st.FirstName,
				"last_name":  st.LastName,
				"status":     interfaceToString(st.Status),
				"id":         st.UserID,
			},
		}
	}

	return result, nil
}

func (s *Service) GetClassSubjects(ctx context.Context, classID uuid.UUID) ([]map[string]interface{}, error) {
	subjects, err := s.store.ListSubjectsWithDetailsByClassInstance(ctx, classID)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(subjects))
	for i, sub := range subjects {
		var teacher interface{}
		if sub.TeacherFirstName != nil && sub.TeacherID.Valid {
			teacher = map[string]interface{}{
				"id": uuid.UUID(sub.TeacherID.Bytes),
				"info": map[string]interface{}{
					"id":         uuid.UUID(sub.TeacherUserID.Bytes),
					"first_name": sub.TeacherFirstName,
					"last_name":  sub.TeacherLastName,
				},
			}
		}
		result[i] = map[string]interface{}{
			"id":          sub.ID,
			"name":        sub.Name,
			"description": sub.Description,
			"updated_at":  sub.CreatedAt.Time.Format(time.RFC3339),
			"teacher":     teacher,
		}
	}

	return result, nil
}

func (s *Service) GetClassTeachers(ctx context.Context, classID uuid.UUID) ([]map[string]interface{}, error) {
	subjects, err := s.store.ListSubjectsWithDetailsByClassInstance(ctx, classID)
	if err != nil {
		return nil, err
	}

	// Group subjects by teacher to avoid duplicates
	teacherMap := make(map[uuid.UUID]map[string]interface{})

	for _, sub := range subjects {
		if !sub.TeacherID.Valid || sub.TeacherFirstName == nil {
			continue
		}

		teacherID := uuid.UUID(sub.TeacherID.Bytes)

		if existing, ok := teacherMap[teacherID]; ok {
			// Add subject to existing teacher's subjects list
			subjectsList := existing["subjects"].([]string)
			existing["subjects"] = append(subjectsList, sub.Name)
		} else {
			// Get teacher's user info for email
			teacher, _ := s.store.GetTeacherWithUser(ctx, teacherID)
			var email *string
			if teacher.Email != nil {
				email = teacher.Email
			}

			teacherMap[teacherID] = map[string]interface{}{
				"id":         teacherID,
				"first_name": sub.TeacherFirstName,
				"last_name":  sub.TeacherLastName,
				"email":      email,
				"subjects":   []string{sub.Name},
			}
		}
	}

	// Convert map to slice
	result := make([]map[string]interface{}, 0, len(teacherMap))
	for _, teacher := range teacherMap {
		result = append(result, teacher)
	}

	return result, nil
}

func (s *Service) GetClassInfo(ctx context.Context, classID uuid.UUID) (map[string]interface{}, error) {
	classInstance, err := s.store.GetClassInstanceWithDetails(ctx, classID)
	if err != nil {
		return nil, ErrClassNotFound
	}

	studentCount, _ := s.store.CountStudentsByClassInstance(ctx, classID)
	subjectCount, _ := s.store.CountSubjectsByClassInstance(ctx, classID)

	return map[string]interface{}{
		"id":             classInstance.ID,
		"custom_name":    classInstance.CustomName,
		"code":           classInstance.ClassCode,
		"name":           classInstance.ClassName,
		"level":          classInstance.Level,
		"grade":          classInstance.Grade,
		"prefix":         classInstance.Prefix,
		"term_name":      classInstance.TermName,
		"academic_year":  classInstance.AcademicYearName,
		"total_students": studentCount,
		"total_subjects": subjectCount,
	}, nil
}

func (s *Service) OpenClassInstance(ctx context.Context, req OpenClassInstanceRequest) (*db.ClassInstance, error) {
	classID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return nil, err
	}

	termID, err := uuid.Parse(req.TermID)
	if err != nil {
		return nil, err
	}

	existing, _ := s.store.GetClassInstanceByClassAndTerm(ctx, db.GetClassInstanceByClassAndTermParams{
		ClassID: classID,
		TermID:  termID,
	})
	if existing.ID != uuid.Nil {
		return nil, ErrClassAlreadyOpen
	}

	var instructorID pgtype.UUID
	if req.InstructorID != "" {
		iid, err := uuid.Parse(req.InstructorID)
		if err == nil {
			instructorID = pgtype.UUID{Bytes: iid, Valid: true}
		}
	}

	var customName *string
	if req.CustomName != "" {
		customName = &req.CustomName
	}

	instance, err := s.store.CreateClassInstance(ctx, db.CreateClassInstanceParams{
		ClassID:      classID,
		TermID:       termID,
		InstructorID: instructorID,
		CustomName:   customName,
	})
	if err != nil {
		return nil, err
	}

	return &instance, nil
}

func (s *Service) DeleteClassInstance(ctx context.Context, classInstanceID uuid.UUID) error {
	_, err := s.store.GetClassInstanceByID(ctx, classInstanceID)
	if err != nil {
		return ErrClassNotFound
	}

	_, err = s.store.DeleteClassInstance(ctx, classInstanceID)
	return err
}

func (s *Service) DeleteClass(ctx context.Context, classID uuid.UUID) error {
	_, err := s.store.GetClassByID(ctx, classID)
	if err != nil {
		return ErrClassNotFound
	}

	_, err = s.store.DeleteClass(ctx, classID)
	return err
}

// ==================== Teacher Management ====================

func (s *Service) GetAllTeachers(ctx context.Context) ([]TeacherResponse, error) {
	teachers, err := s.store.ListTeachersWithUsers(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]TeacherResponse, len(teachers))
	for i, t := range teachers {
		result[i] = TeacherResponse{
			ID: t.TeacherID,
			Info: map[string]interface{}{
				"first_name": t.FirstName,
				"last_name":  t.LastName,
			},
		}
	}

	return result, nil
}

func (s *Service) GetJustTeachers(ctx context.Context) ([]map[string]interface{}, error) {
	teachers, err := s.store.ListTeachersWithUsers(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(teachers))
	for i, t := range teachers {
		result[i] = map[string]interface{}{
			"id":         t.TeacherID,
			"first_name": t.FirstName,
			"last_name":  t.LastName,
		}
	}

	return result, nil
}

func (s *Service) GetTeacherInfo(ctx context.Context, teacherID uuid.UUID) (*TeacherInfoResponse, error) {
	teacher, err := s.store.GetTeacherWithUser(ctx, teacherID)
	if err != nil {
		return nil, ErrTeacherNotFound
	}

	subjects, _ := s.store.ListSubjectsByTeacher(ctx, pgtype.UUID{Bytes: teacherID, Valid: true})

	return &TeacherInfoResponse{
		ID: teacher.TeacherID,
		Info: map[string]interface{}{
			"first_name": teacher.FirstName,
			"last_name":  teacher.LastName,
			"email":      teacher.Email,
			"phone":      teacher.Phone,
		},
		Subjects: subjects,
	}, nil
}

func (s *Service) AssignInstructorToClass(ctx context.Context, req AssignInstructorRequest) error {
	classID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return err
	}

	teacherID, err := uuid.Parse(req.TeacherID)
	if err != nil {
		return err
	}

	instructorID := pgtype.UUID{Bytes: teacherID, Valid: true}
	_, err = s.store.AssignInstructorToClassInstance(ctx, db.AssignInstructorToClassInstanceParams{
		ID:           classID,
		InstructorID: instructorID,
	})
	return err
}

// ==================== Student Management ====================

func (s *Service) GetStudentInfo(ctx context.Context, studentID uuid.UUID) (*StudentInfoResponse, error) {
	student, err := s.store.GetStudentWithUser(ctx, studentID)
	if err != nil {
		return nil, ErrStudentNotFound
	}

	assignmentSubs, _ := s.store.ListAssignmentSubmissionsByStudent(ctx, studentID)
	quizSubs, _ := s.store.ListQuizSubmissionsByStudent(ctx, studentID)

	records := make([]interface{}, 0)
	for _, sub := range assignmentSubs {
		assignment, _ := s.store.GetAssignmentWithDetails(ctx, sub.AssignmentID)
		records = append(records, map[string]interface{}{
			"scores":       []interface{}{sub.Score},
			"subject":      assignment.SubjectName,
			"type":         "assignment",
			"submitted_at": sub.SubmittedAt.Time,
			"max_score":    assignment.MaxScore,
		})
	}
	for _, sub := range quizSubs {
		quiz, _ := s.store.GetQuizWithDetails(ctx, sub.QuizID)
		records = append(records, map[string]interface{}{
			"scores":       []interface{}{sub.Score},
			"subject":      quiz.SubjectName,
			"type":         "quiz",
			"submitted_at": sub.SubmittedAt.Time,
			"max_score":    quiz.NumberOfQuestions,
		})
	}

	return &StudentInfoResponse{
		ID:        student.StudentID,
		FirstName: student.FirstName,
		LastName:  student.LastName,
		Email:     student.Email,
		UserID:    student.UserID,
		Records:   records,
	}, nil
}

func (s *Service) AssignStudentsToClass(ctx context.Context, req AssignStudentsRequest) error {
	classID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return err
	}

	for _, studentIDStr := range req.StudentIDs {
		studentID, err := uuid.Parse(studentIDStr)
		if err != nil {
			continue
		}
		s.store.UpdateStudentClassInstance(ctx, db.UpdateStudentClassInstanceParams{
			ID:              studentID,
			ClassInstanceID: classID,
		})
	}

	return nil
}

func (s *Service) RemoveStudentsFromClass(ctx context.Context) error {
	return ErrCannotRemoveStudent
}

// ==================== Subject Management ====================

func (s *Service) GetAllSubjects(ctx context.Context) ([]SubjectResponse, error) {
	subjects, err := s.store.ListSubjectsWithDetails(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]SubjectResponse, len(subjects))
	for i, sub := range subjects {
		result[i] = SubjectResponse{
			ID:          sub.ID,
			Name:        sub.Name,
			ClassName:   sub.ClassName,
			ClassPrefix: sub.ClassPrefix,
		}
	}

	return result, nil
}

func (s *Service) AddSubjectToClass(ctx context.Context, req AddSubjectRequest) error {
	classID, err := uuid.Parse(req.ClassID)
	if err != nil {
		return err
	}

	var teacherID pgtype.UUID
	if req.TeacherID != "" {
		tid, err := uuid.Parse(req.TeacherID)
		if err == nil {
			teacherID = pgtype.UUID{Bytes: tid, Valid: true}
		}
	}

	var description *string
	if req.Description != "" {
		description = &req.Description
	}

	_, err = s.store.CreateSubject(ctx, db.CreateSubjectParams{
		Name:            req.Name,
		Description:     description,
		TeacherID:       teacherID,
		ClassInstanceID: classID,
	})
	return err
}

func (s *Service) UpdateSubject(ctx context.Context, subjectID uuid.UUID, req UpdateSubjectRequest) error {
	var name, description *string
	var teacherID pgtype.UUID

	if req.Name != "" {
		name = &req.Name
	}
	if req.Description != "" {
		description = &req.Description
	}
	if req.TeacherID != "" {
		tid, err := uuid.Parse(req.TeacherID)
		if err == nil {
			teacherID = pgtype.UUID{Bytes: tid, Valid: true}
		}
	}

	_, err := s.store.UpdateSubject(ctx, db.UpdateSubjectParams{
		ID:          subjectID,
		Name:        name,
		Description: description,
		TeacherID:   teacherID,
	})
	return err
}

func (s *Service) DeleteSubject(ctx context.Context, subjectID uuid.UUID) error {
	_, err := s.store.DeleteSubject(ctx, subjectID)
	return err
}

// ==================== Academic Year & Term Management ====================

func (s *Service) CreateAcademicYear(ctx context.Context, req CreateAcademicYearRequest) (*db.AcademicYear, error) {
	startDate, err := parseDateString(req.StartDate)
	if err != nil {
		return nil, err
	}

	endDate, err := parseDateString(req.EndDate)
	if err != nil {
		return nil, err
	}

	ay, err := s.store.CreateAcademicYear(ctx, db.CreateAcademicYearParams{
		Name:      req.Name,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  boolPtr(false),
	})
	if err != nil {
		return nil, err
	}

	return &ay, nil
}

func (s *Service) GetAcademicYears(ctx context.Context) ([]db.AcademicYear, error) {
	return s.store.ListAcademicYears(ctx)
}

func (s *Service) CreateTerm(ctx context.Context, req CreateTermRequest) (*db.Term, error) {
	ayID, err := uuid.Parse(req.AcademicYearID)
	if err != nil {
		return nil, err
	}

	startDate, err := parseDateString(req.StartDate)
	if err != nil {
		return nil, err
	}

	endDate, err := parseDateString(req.EndDate)
	if err != nil {
		return nil, err
	}

	term, err := s.store.CreateTerm(ctx, db.CreateTermParams{
		Name:           req.Name,
		AcademicYearID: ayID,
		StartDate:      startDate,
		EndDate:        endDate,
		IsActive:       boolPtr(false),
	})
	if err != nil {
		return nil, err
	}

	return &term, nil
}

func (s *Service) GetTerms(ctx context.Context, academicYearID *uuid.UUID) ([]db.Term, error) {
	if academicYearID != nil {
		return s.store.ListTermsByAcademicYear(ctx, *academicYearID)
	}
	return s.store.ListTerms(ctx)
}

func (s *Service) DeleteAcademicYear(ctx context.Context, ayID uuid.UUID) error {
	_, err := s.store.GetAcademicYearByID(ctx, ayID)
	if err != nil {
		return ErrAcademicYearNotFound
	}

	_, err = s.store.DeleteAcademicYear(ctx, ayID)
	return err
}

func (s *Service) DeleteTerm(ctx context.Context, termID uuid.UUID) error {
	_, err := s.store.GetTermByID(ctx, termID)
	if err != nil {
		return ErrTermNotFound
	}

	_, err = s.store.DeleteTerm(ctx, termID)
	return err
}

// ==================== Guardian Management ====================

func (s *Service) GetAllGuardians(ctx context.Context) ([]db.ListGuardiansWithUsersRow, error) {
	return s.store.ListGuardiansWithUsers(ctx)
}

func (s *Service) CreateGuardian(ctx context.Context, req CreateGuardianRequest) (map[string]interface{}, error) {
	email := strings.ToLower(req.Email)
	existing, _ := s.store.GetUserByEmail(ctx, &email)
	if existing.ID != uuid.Nil {
		return nil, ErrEmailAlreadyExists
	}

	password := req.Password
	if password == "" {
		password = "password123"
	}
	hashedPassword, err := util.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user, err := s.store.CreateUser(ctx, db.CreateUserParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     &email,
		Gender:    req.Gender,
		Role:      "parent",
		Password:  hashedPassword,
		// 1. Fix CreateGuardian Status
		Status: db.NullStatusType{StatusType: "active", Valid: true},
		Phone:  req.Phone,
	})
	if err != nil {
		return nil, err
	}

	guardian, err := s.store.CreateGuardian(ctx, user.ID)
	if err != nil {
		s.store.DeleteUser(ctx, user.ID)
		return nil, err
	}

	return map[string]interface{}{
		"id":          user.ID,
		"firstName":   user.FirstName,
		"lastName":    user.LastName,
		"email":       user.Email,
		"guardian_id": guardian.ID,
	}, nil
}

func (s *Service) LinkGuardianToStudent(ctx context.Context, req LinkGuardianStudentRequest) error {
	guardianID, err := uuid.Parse(req.GuardianID)
	if err != nil {
		return err
	}

	studentID, err := uuid.Parse(req.StudentID)
	if err != nil {
		return err
	}

	return s.store.LinkGuardianStudent(ctx, db.LinkGuardianStudentParams{
		GuardianID: guardianID,
		StudentID:  studentID,
	})
}

// ==================== Activity Management ====================

func (s *Service) GetAllActivities(ctx context.Context) ([]db.Activity, error) {
	return s.store.ListActivities(ctx)
}

func (s *Service) CreateActivity(ctx context.Context, userID uuid.UUID, req CreateActivityRequest) (*db.Activity, error) {
	activity, err := s.store.CreateActivity(ctx, db.CreateActivityParams{
		Title:       req.Title,
		Description: req.Description,
		PersonID:    userID,
	})
	if err != nil {
		return nil, err
	}
	return &activity, nil
}

func (s *Service) DeleteActivity(ctx context.Context, activityID uuid.UUID) error {
	_, err := s.store.DeleteActivity(ctx, activityID)
	return err
}

// ==================== Grades ====================

func (s *Service) GetSubjectGrades(ctx context.Context, req GetSubjectGradesRequest) ([]map[string]interface{}, error) {
	subjectID, err := uuid.Parse(req.SubjectID)
	if err != nil {
		return nil, err
	}

	assignments, err := s.store.ListAssignmentsBySubject(ctx, subjectID)
	if err != nil {
		return nil, err
	}

	records := make([]map[string]interface{}, 0)
	for _, assignment := range assignments {
		submissions, _ := s.store.ListSubmissionsWithStudentsByAssignment(ctx, assignment.ID)
		for _, sub := range submissions {
			status := "not_submitted"
			if sub.Status.Valid {
				status = string(sub.Status.SubmissionStatus)
			}
			records = append(records, map[string]interface{}{
				"id":         sub.ID,
				"scores":     sub.Score,
				"max_score":  assignment.MaxScore,
				"updated_at": sub.UpdatedAt.Time.Format(time.RFC3339),
				"status":     status,
				"student": map[string]interface{}{
					"info": map[string]interface{}{
						"first_name": sub.FirstName,
						"last_name":  sub.LastName,
						"id":         sub.CustomID,
						"email":      sub.Email,
					},
				},
			})
		}
	}

	return records, nil
}

func (s *Service) GetAllGrades(ctx context.Context) (*GradesResponse, error) {
	assignments, _ := s.store.ListAssignments(ctx)

	records := make([]interface{}, 0)
	count := 0
	for _, assignment := range assignments {
		if count >= 100 {
			break
		}
		submissions, _ := s.store.ListSubmissionsWithStudentsByAssignment(ctx, assignment.ID)
		for _, sub := range submissions {
			if count >= 100 {
				break
			}
			status := "not_submitted"
			if sub.Status.Valid {
				status = string(sub.Status.SubmissionStatus)
			}
			records = append(records, map[string]interface{}{
				"scores":     sub.Score,
				"max_score":  assignment.MaxScore,
				"updated_at": sub.UpdatedAt.Time.Format(time.RFC3339),
				"status":     status,
				"student": map[string]interface{}{
					"info": map[string]interface{}{
						"first_name": sub.FirstName,
						"last_name":  sub.LastName,
						"id":         sub.CustomID,
						"email":      sub.Email,
					},
				},
			})
			count++
		}
	}

	studentCount, _ := s.store.CountStudents(ctx)
	subjectCount, _ := s.store.CountSubjects(ctx)

	return &GradesResponse{
		Records:       records,
		TotalStudents: studentCount,
		TotalSubjects: subjectCount,
	}, nil
}

// ==================== Automatic Promotion ====================

func (s *Service) AutomaticPromotion(ctx context.Context, req AutomaticPromotionRequest) error {
	var targetTermID uuid.UUID
	if req.TargetTermID != "" {
		var err error
		targetTermID, err = uuid.Parse(req.TargetTermID)
		if err != nil {
			return err
		}
	}

	for _, item := range req.Data {
		code := item.Prefix + "-" + item.Level + "-" + item.Grade

		existingClass, _ := s.store.GetClassByCode(ctx, code)
		var rigidClassID uuid.UUID

		if existingClass.ID == uuid.Nil {
			name := item.Prefix + " " + item.Level + " " + item.Grade
			newClass, err := s.store.CreateClass(ctx, db.CreateClassParams{
				Code:   code,
				Name:   &name,
				Prefix: item.Prefix,
				Level:  item.Level,
				Grade:  item.Grade,
			})
			if err != nil {
				continue
			}
			rigidClassID = newClass.ID
		} else {
			rigidClassID = existingClass.ID
		}

		if targetTermID != uuid.Nil {
			existing, _ := s.store.GetClassInstanceByClassAndTerm(ctx, db.GetClassInstanceByClassAndTermParams{
				ClassID: rigidClassID,
				TermID:  targetTermID,
			})
			if existing.ID == uuid.Nil {
				var customName *string
				if item.CustomName != "" {
					customName = &item.CustomName
				}
				s.store.CreateClassInstance(ctx, db.CreateClassInstanceParams{
					ClassID:    rigidClassID,
					TermID:     targetTermID,
					CustomName: customName,
				})
			}
		}
	}

	return nil
}

// Helper functions

func parseDateString(dateStr string) (pgtype.Date, error) {
	var date pgtype.Date
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
	}

	for _, format := range formats {
		t, err := time.Parse(format, dateStr)
		if err == nil {
			date.Time = t
			date.Valid = true
			return date, nil
		}
	}

	return date, errors.New("invalid date format")
}

func boolPtr(b bool) *bool {
	return &b
}

func interfaceToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case []byte:
		return string(s)
	default:
		return ""
	}
}
func (s *Service) UpdateFeeAdjustmentStatus(ctx context.Context, schoolID uuid.UUID, approverID uuid.UUID, adjustmentID uuid.UUID, status string) (FeeAdjustmentRequestResponse, error) {
	adjustment, err := s.store.GetFeeAdjustmentRequest(ctx, adjustmentID)
	if err != nil {
		return FeeAdjustmentRequestResponse{}, err
	}

	if adjustment.SchoolID != schoolID {
		return FeeAdjustmentRequestResponse{}, fmt.Errorf("adjustment not found in this school")
	}

	updated, err := s.store.UpdateFeeAdjustmentStatus(ctx, db.UpdateFeeAdjustmentStatusParams{
		ID:         adjustmentID,
		Status:     db.NullOperationStatus{OperationStatus: db.OperationStatus(status), Valid: true},
		ApproverID: pgtype.UUID{Bytes: approverID, Valid: true},
	})
	if err != nil {
		return FeeAdjustmentRequestResponse{}, err
	}

	if status == "approved" {
		// 1. Get current amount
		// Default to fee structure amount
		fs, err := s.store.GetFeeStructure(ctx, adjustment.FeeStructureID)
		if err != nil {
			return FeeAdjustmentRequestResponse{}, fmt.Errorf("failed to get fee structure: %w", err)
		}

		currentAmount := util.NumericToFloat64(fs.Amount)

		// Check if student fee already exists
		sf, err := s.store.GetStudentFee(ctx, db.GetStudentFeeParams{
			StudentID:      adjustment.StudentID,
			FeeStructureID: adjustment.FeeStructureID,
		})

		exists := true
		if err != nil {
			exists = false
		} else {
			currentAmount = util.NumericToFloat64(sf.AmountDue)
		}

		// 2. Calculate new amount
		adjAmount := util.NumericToFloat64(adjustment.Amount)
		newAmount := currentAmount

		if adjustment.AdjustmentType == db.FeeAdjustmentTypeScholarship ||
			adjustment.AdjustmentType == db.FeeAdjustmentTypeWaiver ||
			adjustment.AdjustmentType == db.FeeAdjustmentTypeDiscount {
			newAmount = currentAmount - adjAmount
		} else if adjustment.AdjustmentType == db.FeeAdjustmentTypeAdjustment ||
			adjustment.AdjustmentType == db.FeeAdjustmentTypeCorrection {
			newAmount = currentAmount - adjAmount
		}

		if !exists {
			// Create student fee record
			_, err = s.store.AssignFeeToStudent(ctx, db.AssignFeeToStudentParams{
				StudentID:      adjustment.StudentID,
				FeeStructureID: adjustment.FeeStructureID,
				AmountDue:      util.Float64ToNumeric(newAmount),
			})
		} else {
			// Update existing record
			err = s.store.UpdateStudentFeeAmount(ctx, db.UpdateStudentFeeAmountParams{
				StudentID:      adjustment.StudentID,
				FeeStructureID: adjustment.FeeStructureID,
				AmountDue:      util.Float64ToNumeric(newAmount),
			})
		}

		if err != nil {
			return FeeAdjustmentRequestResponse{}, fmt.Errorf("adjustment approved but failed to update student fee: %w", err)
		}
	}

	res := FeeAdjustmentRequestResponse{
		ID:             updated.ID,
		StudentID:      updated.StudentID,
		FeeStructureID: updated.FeeStructureID,
		RequesterID:    updated.RequesterID,
		AdjustmentType: string(updated.AdjustmentType),
		Amount:         util.NumericToFloat64(updated.Amount),
		Notes:          updated.Notes,
		Status:         string(updated.Status.OperationStatus),
		CreatedAt:      util.FormatTimestamp(updated.CreatedAt),
	}

	if updated.ApproverID.Valid {
		id := uuid.UUID(updated.ApproverID.Bytes)
		res.ApproverID = &id
	}

	return res, nil
}

func (s *Service) UpdateFeeStructureStatus(ctx context.Context, schoolID uuid.UUID, structureID uuid.UUID, status string) (FeeStructureResponse, error) {
	updated, err := s.store.UpdateFeeStructureStatus(ctx, db.UpdateFeeStructureStatusParams{
		ID:       structureID,
		SchoolID: schoolID,
		Status:   db.NullOperationStatus{OperationStatus: db.OperationStatus(status), Valid: true},
	})
	if err != nil {
		return FeeStructureResponse{}, err
	}

	// Fetch full details for the response
	row, err := s.store.GetFeeStructure(ctx, structureID)
	if err != nil {
		// Fallback to basic mapping if full row fetch fails
		return FeeStructureResponse{
			ID:     updated.ID,
			Name:   updated.Name,
			Amount: util.NumericToFloat64(updated.Amount),
			Status: string(updated.Status.OperationStatus),
		}, nil
	}

	return FeeStructureResponse{
		ID:             row.ID,
		Name:           row.Name,
		Amount:         util.NumericToFloat64(row.Amount),
		Description:    row.Description,
		Type:           string(row.Type),
		AcademicYearID: row.AcademicYearID,
		TermID:         row.TermID,
		Status:         string(row.Status.OperationStatus),
		CreatedAt:      util.FormatTimestamp(row.CreatedAt),
	}, nil
}

func (s *Service) ListFeeStructures(ctx context.Context, schoolID uuid.UUID) ([]FeeStructureResponse, error) {
	rows, err := s.store.ListFeeStructures(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	res := make([]FeeStructureResponse, 0, len(rows))
	for _, row := range rows {
		fs := FeeStructureResponse{
			ID:               row.ID,
			Name:             row.Name,
			Amount:           util.NumericToFloat64(row.Amount),
			Description:      row.Description,
			Type:             string(row.Type),
			AcademicYearID:   row.AcademicYearID,
			AcademicYearName: row.AcademicYearName,
			TermID:           row.TermID,
			TermName:         row.TermName,
			CreatedAt:        util.FormatTimestamp(row.CreatedAt),
			ClassName:        row.ClassName,
			ClassCode:        row.ClassCode,
		}

		if row.ClassID.Valid {
			id := uuid.UUID(row.ClassID.Bytes)
			fs.ClassID = &id
		}

		if row.Status.Valid {
			fs.Status = string(row.Status.OperationStatus)
		} else {
			fs.Status = "pending"
		}

		res = append(res, fs)
	}

	return res, nil
}

// ==================== Attendance Settings ====================

func (s *Service) GetAttendanceSettings(ctx context.Context, schoolID uuid.UUID) (*AttendanceSettings, error) {
	features, err := s.store.GetSchoolFeatures(ctx, schoolID)
	if err != nil {
		return nil, err
	}

	for _, f := range features {
		if f.FeatureName == "attendance" {
			if f.Config == nil {
				return &AttendanceSettings{Mode: "subject"}, nil
			}

			var settings AttendanceSettings
			err := json.Unmarshal(f.Config, &settings)
			if err != nil {
				return &AttendanceSettings{Mode: "subject"}, nil
			}
			return &settings, nil
		}
	}

	return &AttendanceSettings{Mode: "subject"}, nil
}

func (s *Service) UpdateAttendanceSettings(ctx context.Context, schoolID uuid.UUID, req UpdateAttendanceSettingsRequest) error {
	config, err := json.Marshal(req)
	if err != nil {
		return err
	}

	isEnabled := true
	_, err = s.store.CreateSchoolFeature(ctx, db.CreateSchoolFeatureParams{
		SchoolID:    schoolID,
		FeatureName: "attendance",
		IsEnabled:   &isEnabled,
		Config:      config,
	})

	return err
}
