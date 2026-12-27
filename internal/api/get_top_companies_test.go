package api_test

import (
	"errors"
	"net/http"
	"net/http/httptest"

	"github.com/OutOfStack/game-library/internal/model"
	"github.com/OutOfStack/game-library/internal/pkg/td"
	mock "go.uber.org/mock/gomock"
)

func (s *TestSuite) TestTopGetCompanies_Success() {
	companies := []string{
		model.CompanyTypePublisher,
		model.CompanyTypeDeveloper,
	}
	companyType := companies[td.Intn(len(companies))]
	req := httptest.NewRequestWithContext(s.T().Context(), http.MethodGet, "/company/top/?type="+companyType, nil)

	s.gameFacadeMock.EXPECT().GetTopCompanies(mock.Any(), companyType, int64(10)).Return([]model.Company{
		{ID: 1, Name: "Developer 1"},
		{ID: 2, Name: "Publisher 2"},
	}, nil)

	s.handler.GetTopCompanies(s.httpResponse, req)

	s.Equal(http.StatusOK, s.httpResponse.Code)
	s.JSONEq(`[
			{"id": 1, "name": "Developer 1"},
			{"id": 2, "name": "Publisher 2"}
		]`, s.httpResponse.Body.String())
}

func (s *TestSuite) Test_GetTopCompanies_AllDevelopers() {
	req := httptest.NewRequestWithContext(s.T().Context(), http.MethodGet, "/api/companies/top?type=dev&all=true", nil)
	s.gameFacadeMock.EXPECT().GetTopCompanies(mock.Any(), model.CompanyTypeDeveloper, int64(0)).Return([]model.Company{
		{ID: 42, Name: "Studio"},
	}, nil)

	s.handler.GetTopCompanies(s.httpResponse, req)

	s.Equal(http.StatusOK, s.httpResponse.Code)
	s.JSONEq(`[{"id":42,"name":"Studio"}]`, s.httpResponse.Body.String())
}

func (s *TestSuite) Test_GetTopCompanies_TopPublishers() {
	req := httptest.NewRequestWithContext(s.T().Context(), http.MethodGet, "/api/companies/top?type=pub&all=false", nil)
	s.gameFacadeMock.EXPECT().GetTopCompanies(mock.Any(), model.CompanyTypePublisher, int64(10)).Return(nil, nil)

	s.handler.GetTopCompanies(s.httpResponse, req)

	s.Equal(http.StatusOK, s.httpResponse.Code)
	s.JSONEq(`[]`, s.httpResponse.Body.String())
}

func (s *TestSuite) Test_GetTopCompanies_InvalidAll() {
	req := httptest.NewRequestWithContext(s.T().Context(), http.MethodGet, "/api/companies/top?type=pub&all=invalid", nil)

	s.handler.GetTopCompanies(s.httpResponse, req)

	s.Equal(http.StatusBadRequest, s.httpResponse.Code)
}

func (s *TestSuite) TestTopGetCompanies_Error() {
	companies := []string{
		model.CompanyTypePublisher,
		model.CompanyTypeDeveloper,
	}
	companyType := companies[td.Intn(len(companies))]
	req := httptest.NewRequestWithContext(s.T().Context(), http.MethodGet, "/company/top/?type="+companyType, nil)

	s.gameFacadeMock.EXPECT().GetTopCompanies(mock.Any(), companyType, int64(10)).Return(nil, errors.New("new error"))

	s.handler.GetTopCompanies(s.httpResponse, req)

	s.Equal(http.StatusInternalServerError, s.httpResponse.Code)
}

func (s *TestSuite) TestTopGetCompanies_NoTypeProvided() {
	s.handler.GetTopCompanies(s.httpResponse, s.httpRequest)

	s.Equal(http.StatusBadRequest, s.httpResponse.Code)
	s.JSONEq(`{"error":"invalid company type: should be one of [dev, pub]"}`, s.httpResponse.Body.String())
}

func (s *TestSuite) TestTopGetCompanies_InvalidType() {
	req := httptest.NewRequestWithContext(s.T().Context(), http.MethodGet, "/company/top/?type=invalid", nil)

	s.handler.GetTopCompanies(s.httpResponse, req)

	s.Equal(http.StatusBadRequest, s.httpResponse.Code)
	s.JSONEq(`{"error":"invalid company type: should be one of [dev, pub]"}`, s.httpResponse.Body.String())
}
