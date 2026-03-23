package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

const (
	AuthorizationHeaderKey  = "authorization"
	AuthorizationTypeBearer = "bearer"
	AuthorizationPayloadKey = "authorization_payload"
	UserIDKey               = "user_id"
	UserRoleKey             = "user_role"
	SchoolIDKey             = "school_id"
	TeacherIDKey            = "teacher_id"
	StudentIDKey            = "student_id"
	ClassInstanceIDKey      = "class_instance_id"
)

type AuthMiddleware struct {
	tokenMaker *util.PasetoMaker
	store      db.Querier
}

func NewAuthMiddleware(tokenMaker *util.PasetoMaker, store db.Querier) *AuthMiddleware {
	return &AuthMiddleware{
		tokenMaker: tokenMaker,
		store:      store,
	}
}

// AuthUser authenticates the user from the token
func (m *AuthMiddleware) AuthUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorizationHeader := c.GetHeader(AuthorizationHeaderKey)

		if len(authorizationHeader) == 0 {
			err := errors.New("authorization header is not provided")
			c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
				Success: false,
				Message: "Unauthorized",
				Error:   err.Error(),
			})
			return
		}

		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			err := errors.New("invalid authorization header format")
			c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
				Success: false,
				Message: "Unauthorized",
				Error:   err.Error(),
			})
			return
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != AuthorizationTypeBearer {
			err := errors.New("unsupported authorization type")
			c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
				Success: false,
				Message: "Unauthorized",
				Error:   err.Error(),
			})
			return
		}

		accessToken := fields[1]
		payload, err := m.tokenMaker.VerifyToken(accessToken)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
				Success: false,
				Message: "Unauthorized",
				Error:   err.Error(),
			})
			return
		}

		// Get user from database
		user, err := m.store.GetUserByID(context.Background(), payload.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
				Success: false,
				Message: "User not found",
				Error:   err.Error(),
			})
			return
		}

		c.Set(AuthorizationPayloadKey, payload)
		c.Set(UserIDKey, user.ID)
		c.Set(UserRoleKey, user.Role)

		// Handle School ID
		// 1. Check for School Switcher Header (Super Admin / IT Support Only)
		schoolHeader := c.GetHeader("X-School-ID")
		if (user.Role == "it_support") && schoolHeader != "" {
			parsedSchoolID, err := uuid.Parse(schoolHeader)
			if err == nil {
				c.Set(SchoolIDKey, parsedSchoolID)
			}
		} else {
			// 2. Fallback to Token/User School ID
			if payload.SchoolID.Valid {
				c.Set(SchoolIDKey, payload.SchoolID.UUID)
			} else if user.SchoolID.Valid {
				c.Set(SchoolIDKey, user.SchoolID.Bytes)
			}
		}
		c.Next()
	}
}

// SubscriptionMiddleware checks if the school has an active subscription and optional module access
func (m *AuthMiddleware) SubscriptionMiddleware(moduleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Get School ID from context
		schoolIDVal, exists := c.Get(SchoolIDKey)
		if !exists {
			roleVal, roleExists := c.Get(UserRoleKey)
			if roleExists && roleVal == "super_admin" {
				c.Next()
				return
			}

			c.AbortWithStatusJSON(http.StatusForbidden, util.ErrorResponse{
				Success: false,
				Message: "Forbidden",
				Error:   "user is not associated with a school",
			})
			return
		}
		schoolID := schoolIDVal.(uuid.UUID)

		// 2. Check Active Subscription
		// We use GetActiveSubscriptionBySchool which already checks status='active' AND expiry_date > now()
		sub, err := m.store.GetActiveSubscriptionBySchool(context.Background(), schoolID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, util.ErrorResponse{
				Success: false,
				Message: "Subscription Expired",
				Error:   "school subscription is inactive or expired",
			})
			return
		}

		// 3. Check Module Access (if moduleName is provided)
		if moduleName != "" {
			// Check if this module is an item in the active subscription
			items, err := m.store.GetSubscriptionItems(context.Background(), sub.ID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, util.ErrorResponse{
					Success: false,
					Message: "Internal Server Error",
					Error:   "failed to check subscription items",
				})
				return
			}

			hasAccess := false
			for _, item := range items {
				if item.ItemName == moduleName {
					hasAccess = true
					break
				}
			}

			// If not in items, check legacy/admin-only modules if any exist
			if !hasAccess {
				// Some modules might be perpetual or granted differently
				// For now, if it's not in the active subscription items, deny.
				c.AbortWithStatusJSON(http.StatusForbidden, util.ErrorResponse{
					Success: false,
					Message: "Forbidden",
					Error:   fmt.Sprintf("school does not have active subscription for module: %s", moduleName),
				})
				return
			}
		}

		c.Next()
	}
}

// RequireRoles checks if the user has one of the required roles
func (m *AuthMiddleware) RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get(UserRoleKey)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
				Success: false,
				Message: "Unauthorized",
				Error:   "user role not found",
			})
			return
		}

		// Convert role to string
		userRoleString := interfaceToString(userRole)

		hasRole := false
		for _, role := range roles {
			if userRoleString == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.AbortWithStatusJSON(http.StatusForbidden, util.ErrorResponse{
				Success: false,
				Message: "Forbidden",
				Error:   "insufficient permissions",
			})
			return
		}

		// Load role-specific IDs
		userID, _ := c.Get(UserIDKey)
		userUUID := userID.(uuid.UUID)

		switch userRoleString {
		case "teacher":
			teacher, err := m.store.GetTeacherByUserID(context.Background(), userUUID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
					Success: false,
					Message: "Teacher profile not found",
					Error:   err.Error(),
				})
				return
			}
			c.Set(TeacherIDKey, teacher.ID)

		case "student":
			student, err := m.store.GetStudentByUserID(context.Background(), userUUID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, util.ErrorResponse{
					Success: false,
					Message: "Student profile not found",
					Error:   err.Error(),
				})
				return
			}
			c.Set(StudentIDKey, student.ID)
			c.Set(ClassInstanceIDKey, student.ClassInstanceID)
		}

		c.Next()
	}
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
