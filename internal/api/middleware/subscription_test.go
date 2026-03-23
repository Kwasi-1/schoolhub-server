package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	mockdb "github.com/mhilson/scholarhub-backend/db/mock"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/util"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestSubscriptionMiddleware(t *testing.T) {
	schoolID := uuid.New()

	testCases := []struct {
		name          string
		moduleName    string
		setupAuth     func(t *testing.T, request *http.Request, tokenMaker *util.PasetoMaker)
		buildStubs    func(store *mockdb.MockQuerier)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:       "NoSchoolID",
			moduleName: "teacher",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker *util.PasetoMaker) {
			},
			buildStubs: func(store *mockdb.MockQuerier) {
				// No calls expected
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
		{
			name:       "InactiveSubscription",
			moduleName: "teacher",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker *util.PasetoMaker) {
			},
			buildStubs: func(store *mockdb.MockQuerier) {
				store.EXPECT().
					GetActiveSubscriptionBySchool(gomock.Any(), gomock.Eq(schoolID)).
					Return(db.Subscription{}, errors.New("no active subscription"))
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
		{
			name:       "ActiveSubscription_NoModuleAccess",
			moduleName: "teacher",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker *util.PasetoMaker) {
			},
			buildStubs: func(store *mockdb.MockQuerier) {
				subID := uuid.New()
				store.EXPECT().
					GetActiveSubscriptionBySchool(gomock.Any(), gomock.Eq(schoolID)).
					Return(db.Subscription{
						ID: subID,
					}, nil)

				store.EXPECT().
					GetSubscriptionItems(gomock.Any(), gomock.Eq(subID)).
					Return([]db.SubscriptionItem{
						{ItemName: "student"},
					}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
		{
			name:       "ActiveSubscription_HasModuleAccess",
			moduleName: "teacher",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker *util.PasetoMaker) {
			},
			buildStubs: func(store *mockdb.MockQuerier) {
				subID := uuid.New()
				store.EXPECT().
					GetActiveSubscriptionBySchool(gomock.Any(), gomock.Eq(schoolID)).
					Return(db.Subscription{
						ID: subID,
					}, nil)

				store.EXPECT().
					GetSubscriptionItems(gomock.Any(), gomock.Eq(subID)).
					Return([]db.SubscriptionItem{
						{ItemName: "teacher"},
					}, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:       "ActiveSubscription_DBError",
			moduleName: "teacher",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker *util.PasetoMaker) {
			},
			buildStubs: func(store *mockdb.MockQuerier) {
				store.EXPECT().
					GetActiveSubscriptionBySchool(gomock.Any(), gomock.Eq(schoolID)).
					Return(db.Subscription{}, errors.New("db error"))
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockQuerier(ctrl)
			tc.buildStubs(store)

			// Setup Middleware
			tokenMaker, _ := util.NewPasetoMaker("12345678901234567890123456789012")
			authMiddleware := NewAuthMiddleware(tokenMaker, store)

			// Setup Gin
			gin.SetMode(gin.TestMode)
			router := gin.New()

			// Inject middleware
			router.GET(
				"/auth",
				func(c *gin.Context) {
					// Manually inject SchoolID for test cases that expect it
					// "NoSchoolID" case will skip this
					if tc.name != "NoSchoolID" {
						c.Set(SchoolIDKey, schoolID)
					}
					// Proceed to SubscriptionMiddleware
					c.Next()
				},
				authMiddleware.SubscriptionMiddleware(tc.moduleName),
				func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{})
				},
			)

			recorder := httptest.NewRecorder()
			request, err := http.NewRequest(http.MethodGet, "/auth", nil)
			require.NoError(t, err)

			router.ServeHTTP(recorder, request)
			tc.checkResponse(t, recorder)
		})
	}
}
