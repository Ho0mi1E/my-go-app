package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mockdb "github.com/cyril/simple_bank/db/mock"
	db "github.com/cyril/simple_bank/db/sqlc"
	"github.com/cyril/simple_bank/token"
	"github.com/cyril/simple_bank/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestGetAccountAPI(t *testing.T) {
	user, _ := randomUser(t)
	account := randomAccount(user.Username)

	testCases := []struct {
		name          string
		accountID     int64
		setupAuth     func(t *testing.T, request *http.Request, tokenMaker token.Maker)
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recoder *httptest.ResponseRecorder)
	}{
		{name: "OK",
			accountID: account.ID,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetAccount(gomock.Any(), gomock.Eq(account.ID)).
					Times(1).
					Return(account, nil)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recoder.Code)
				requireBodyMatchAccount(t, recoder.Body, account)
			},
		},

		{name: "Uauthorized",
			accountID: account.ID,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetAccount(gomock.Any(), gomock.Eq(account.ID)).
					Times(1).
					Return(account, nil)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, "unauthorized_user", time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recoder.Code)
			},
		},

		{name: "NoAuthorization",
			accountID: account.ID,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetAccount(gomock.Any(), gomock.Any()).
					Times(0)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnauthorized, recoder.Code)
			},
		},

		{name: "NotFound",
			accountID: account.ID,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetAccount(gomock.Any(), gomock.Eq(account.ID)).
					Times(1).
					Return(db.Account{}, sql.ErrNoRows)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusNotFound, recoder.Code)
			},
		},

		{name: "InternalError",
			accountID: account.ID,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetAccount(gomock.Any(), gomock.Eq(account.ID)).
					Times(1).
					Return(db.Account{}, sql.ErrConnDone)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recoder.Code)
			},
		},

		{name: "InvalidId",
			accountID: 0,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					GetAccount(gomock.Any(), gomock.Any()).
					Times(0)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusBadRequest, recoder.Code)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			t.Parallel()

			store := mockdb.NewMockStore(ctrl)
			tc.buildStubs(store)

			server := NewTestServer(t, store)
			recorder := httptest.NewRecorder()

			url := fmt.Sprintf("/accounts/%d", tc.accountID)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			require.NoError(t, err)
			tc.setupAuth(t, request, server.tokenMaker)
			server.router.ServeHTTP(recorder, request)
			tc.checkResponse(t, recorder)
		})
	}

}

func TestCreateAccountAPI(t *testing.T) {
	user, _ := randomUser(t)
	account := randomAccount(user.Username)
	account.Balance = 0

	testCases := []struct {
		name          string
		body          gin.H
		setupAuth     func(t *testing.T, request *http.Request, tokenMaker token.Maker)
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recoder *httptest.ResponseRecorder)
	}{
		{name: "OK",
			body: gin.H{
				"owner":    account.Owner,
				"currency": account.Currency,
			},
			buildStubs: func(store *mockdb.MockStore) {
				arg := db.CreateAccountParams{
					Owner:    account.Owner,
					Currency: account.Currency,
					Balance:  0, // Начальный баланс всегда 0
				}
				store.EXPECT().
					CreateAccount(gomock.Any(), gomock.Eq(arg)).
					Times(1).
					Return(account, nil)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recoder.Code)
				requireBodyMatchAccount(t, recoder.Body, account)
			},
		},

		{name: "InternalError",
			body: gin.H{
				"owner":    account.Owner,
				"currency": account.Currency,
			},
			buildStubs: func(store *mockdb.MockStore) {
				arg := db.CreateAccountParams{
					Owner:    account.Owner,
					Currency: account.Currency,
					Balance:  0, // Начальный баланс всегда 0
				}
				store.EXPECT().
					CreateAccount(gomock.Any(), gomock.Eq(arg)).
					Times(1).
					Return(db.Account{}, sql.ErrConnDone)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recoder.Code)
			},
		},

		{name: "BadRequest",
			body: gin.H{
				"owner": account.Owner,
			},
			buildStubs: func(store *mockdb.MockStore) {

				store.EXPECT().
					CreateAccount(gomock.Any(), gomock.Any()).
					Times(0)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusBadRequest, recoder.Code)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			t.Parallel()

			store := mockdb.NewMockStore(ctrl)
			tc.buildStubs(store)

			server := NewTestServer(t, store)
			recorder := httptest.NewRecorder()

			data, err := json.Marshal(tc.body)
			require.NoError(t, err)

			url := "/accounts"
			request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
			require.NoError(t, err)
			request.Header.Set("Content-Type", "application/json")
			tc.setupAuth(t, request, server.tokenMaker)
			server.router.ServeHTTP(recorder, request)
			tc.checkResponse(t, recorder)
		})
	}

}

// func TestUpdateAccountAPI(t *testing.T) {
// 	var amount int64 = 10

// 	testCases := []struct {
// 		name          string
// 		id            int64
// 		body          gin.H
// 		buildStubs    func(store *mockdb.MockStore, account db.Account)
// 		checkResponse func(t *testing.T, recoder *httptest.ResponseRecorder, account db.Account)
// 	}{
// 		{name: "OK",
// 			body: gin.H{
// 				"amount": amount,
// 			},
// 			buildStubs: func(store *mockdb.MockStore, account db.Account) {
// 				arg := db.AddAccountBalanceParams{
// 					ID:     account.ID,
// 					Amount: amount,
// 				}
// 				store.EXPECT().
// 					AddAccountBalance(gomock.Any(), gomock.Eq(arg)).
// 					Times(1).
// 					Return(account, nil)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder, account db.Account) {
// 				require.Equal(t, http.StatusOK, recoder.Code)
// 				requireBodyMatchAccount(t, recoder.Body, account)
// 			},
// 		},

// 		{name: "InternalError",
// 			body: gin.H{
// 				"amount": amount,
// 			},
// 			buildStubs: func(store *mockdb.MockStore, account db.Account) {
// 				arg := db.AddAccountBalanceParams{
// 					ID:     account.ID,
// 					Amount: amount,
// 				}
// 				store.EXPECT().
// 					AddAccountBalance(gomock.Any(), gomock.Eq(arg)).
// 					Times(1).
// 					Return(db.Account{}, sql.ErrConnDone)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder, account db.Account) {
// 				require.Equal(t, http.StatusInternalServerError, recoder.Code)
// 			},
// 		},

// 		{name: "BadRequest_IncorrectID",
// 			body: gin.H{
// 				"amount": amount,
// 			},
// 			id: -1,
// 			buildStubs: func(store *mockdb.MockStore, account db.Account) {
// 				store.EXPECT().
// 					AddAccountBalance(gomock.Any(), gomock.Any()).
// 					Times(0)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder, account db.Account) {
// 				require.Equal(t, http.StatusBadRequest, recoder.Code)
// 			},
// 		},

// 		{name: "BadRequest_IncorrectAmount",
// 			body: gin.H{
// 				"amount": "amount",
// 			},
// 			buildStubs: func(store *mockdb.MockStore, account db.Account) {
// 				store.EXPECT().
// 					AddAccountBalance(gomock.Any(), gomock.Any()).
// 					Times(0)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder, account db.Account) {
// 				require.Equal(t, http.StatusBadRequest, recoder.Code)
// 			},
// 		},
// 		{name: "NoFound",
// 			body: gin.H{
// 				"amount": 10,
// 			},
// 			buildStubs: func(store *mockdb.MockStore, account db.Account) {
// 				arg := db.AddAccountBalanceParams{
// 					ID:     account.ID,
// 					Amount: amount,
// 				}
// 				store.EXPECT().
// 					AddAccountBalance(gomock.Any(), gomock.Eq(arg)).
// 					Times(1).
// 					Return(db.Account{}, sql.ErrNoRows)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder, account db.Account) {
// 				require.Equal(t, http.StatusNotFound, recoder.Code)
// 			},
// 		},
// 	}

// 	for i := range testCases {
// 		tc := testCases[i]

// 		t.Run(tc.name, func(t *testing.T) {
// 			ctrl := gomock.NewController(t)
// 			t.Parallel()
// 			user, _ := randomUser(t)
// 			account := randomAccount(user.Username)
// 			account.Balance += amount

// 			accountID := tc.id
// 			if accountID == 0 {
// 				accountID = account.ID
// 			}

// 			store := mockdb.NewMockStore(ctrl)
// 			tc.buildStubs(store, account)

// 			server := NewTestServer(t, store)
// 			recorder := httptest.NewRecorder()

// 			data, err := json.Marshal(tc.body)
// 			require.NoError(t, err)

// 			url := fmt.Sprintf("/accounts/%d", accountID)
// 			request, err := http.NewRequest(http.MethodPatch, url, bytes.NewReader(data))
// 			require.NoError(t, err)
// 			request.Header.Set("Content-Type", "application/json")
// 			server.router.ServeHTTP(recorder, request)
// 			tc.checkResponse(t, recorder, account)
// 		})
// 	}

// }

func TestListAccountAPI(t *testing.T) {
	user, _ := randomUser(t)
	accounts := make([]db.Account, 0, 5)
	for range 5 {
		accounts = append(accounts, randomAccount(user.Username))
	}
	var pageID int32 = 1
	var pageSize int32 = 5

	testCases := []struct {
		name          string
		pageSize      int32
		pageID        int32
		setupAuth     func(t *testing.T, request *http.Request, tokenMaker token.Maker)
		buildStubs    func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recoder *httptest.ResponseRecorder)
	}{
		{name: "OK",
			pageID:   pageID,
			pageSize: pageSize,
			buildStubs: func(store *mockdb.MockStore) {
				arg := db.ListAccountsParams{
					Owner:  user.Username,
					Limit:  pageSize,
					Offset: (pageID - 1) * pageSize,
				}
				store.EXPECT().
					ListAccounts(gomock.Any(), gomock.Eq(arg)).
					Times(1).
					Return(accounts, nil)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recoder.Code)
				requireBodyMatchAccounts(t, recoder.Body, accounts)

			},
		},

		{name: "InternalError",
			pageID:   pageID,
			pageSize: pageSize,
			buildStubs: func(store *mockdb.MockStore) {
				arg := db.ListAccountsParams{
					Owner:  user.Username,
					Limit:  pageSize,
					Offset: (pageID - 1) * pageSize,
				}
				store.EXPECT().
					ListAccounts(gomock.Any(), gomock.Eq(arg)).
					Times(1).
					Return([]db.Account{}, sql.ErrConnDone)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusInternalServerError, recoder.Code)
			},
		},

		{name: "BadRequest_IncorrectPageID",
			pageID:   0,
			pageSize: pageSize,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					ListAccounts(gomock.Any(), gomock.Any()).
					Times(0)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusBadRequest, recoder.Code)
			},
		},

		{name: "BadRequest_IncorrectPageSize",
			pageID:   pageID,
			pageSize: 100,
			buildStubs: func(store *mockdb.MockStore) {
				store.EXPECT().
					ListAccounts(gomock.Any(), gomock.Any()).
					Times(0)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusBadRequest, recoder.Code)
			},
		},
		{name: "StatusOK_Empty",
			pageID:   pageID,
			pageSize: pageSize,
			buildStubs: func(store *mockdb.MockStore) {
				arg := db.ListAccountsParams{
					Owner:  user.Username,
					Limit:  pageSize,
					Offset: (pageID - 1) * pageSize,
				}
				store.EXPECT().
					ListAccounts(gomock.Any(), gomock.Eq(arg)).
					Times(1).
					Return([]db.Account{}, nil)
			},
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				addAuthorization(t, request, tokenMaker, authoriationTypeBearer, user.Username, time.Minute)
			},
			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recoder.Code)
				requireBodyMatchAccounts(t, recoder.Body, []db.Account{})
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			store := mockdb.NewMockStore(ctrl)
			tc.buildStubs(store)

			server := NewTestServer(t, store)
			recorder := httptest.NewRecorder()

			url := fmt.Sprintf("/accounts?page_id=%d&page_size=%d", tc.pageID, tc.pageSize)
			request, err := http.NewRequest(http.MethodGet, url, nil)
			require.NoError(t, err)
			tc.setupAuth(t, request, server.tokenMaker)
			server.router.ServeHTTP(recorder, request)
			tc.checkResponse(t, recorder)
		})
	}

}

// func TestDeleteAccountAPI(t *testing.T) {
// 	var accountID int64 = 1

// 	testCases := []struct {
// 		name          string
// 		accountID     int64
// 		buildStubs    func(store *mockdb.MockStore)
// 		checkResponse func(t *testing.T, recoder *httptest.ResponseRecorder)
// 	}{
// 		{name: "OK",
// 			accountID: accountID,
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					DeleteAccount(gomock.Any(), gomock.Eq(accountID)).
// 					Times(1).
// 					Return(accountID, nil)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
// 				require.Equal(t, http.StatusOK, recoder.Code)

// 			},
// 		},

// 		{name: "InternalError",
// 			accountID: accountID,
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					DeleteAccount(gomock.Any(), gomock.Eq(accountID)).
// 					Times(1).
// 					Return(int64(0), sql.ErrConnDone)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
// 				require.Equal(t, http.StatusInternalServerError, recoder.Code)
// 			},
// 		},

// 		{name: "BadRequest",
// 			accountID: 0,
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					DeleteAccount(gomock.Any(), gomock.Any()).
// 					Times(0)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
// 				require.Equal(t, http.StatusBadRequest, recoder.Code)
// 			},
// 		},
// 		{name: "NotFound",
// 			accountID: accountID,
// 			buildStubs: func(store *mockdb.MockStore) {
// 				store.EXPECT().
// 					DeleteAccount(gomock.Any(), gomock.Eq(accountID)).
// 					Times(1).
// 					Return(int64(0), sql.ErrNoRows)
// 			},
// 			checkResponse: func(t *testing.T, recoder *httptest.ResponseRecorder) {
// 				require.Equal(t, http.StatusNotFound, recoder.Code)
// 			},
// 		},
// 	}

// 	for i := range testCases {
// 		tc := testCases[i]

// 		t.Run(tc.name, func(t *testing.T) {
// 			ctrl := gomock.NewController(t)
// 			t.Parallel()

// 			store := mockdb.NewMockStore(ctrl)
// 			tc.buildStubs(store)

// 			server := NewTestServer(t, store)
// 			recorder := httptest.NewRecorder()

// 			url := fmt.Sprintf("/accounts/%d", tc.accountID)
// 			request, err := http.NewRequest(http.MethodDelete, url, nil)
// 			require.NoError(t, err)
// 			server.router.ServeHTTP(recorder, request)
// 			tc.checkResponse(t, recorder)
// 		})
// 	}

// }

func randomAccount(owner string) db.Account {
	return db.Account{
		ID:       util.RandomInt(1, 1000),
		Owner:    owner,
		Balance:  util.RandomMoney(),
		Currency: util.RandomCurrency(),
	}
}

func requireBodyMatchAccount(t *testing.T, body *bytes.Buffer, account db.Account) {
	data, err := io.ReadAll(body)
	require.NoError(t, err)

	var gotAccount db.Account
	err = json.Unmarshal(data, &gotAccount)
	require.NoError(t, err)
	require.Equal(t, account, gotAccount)
}

func requireBodyMatchAccounts(t *testing.T, body *bytes.Buffer, accounts []db.Account) {
	data, err := io.ReadAll(body)
	require.NoError(t, err)

	var gotAccounts []db.Account
	err = json.Unmarshal(data, &gotAccounts)
	require.NoError(t, err)
	require.Equal(t, accounts, gotAccounts)
}
