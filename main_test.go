package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
 
	// Полное количество кафе в Москве
	totalMoscow := len(cafeList["moscow"])
 
	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},                                // count=0 → ни одного кафе
		{1, 1},                                // count=1 → одно кафе
		{2, 2},                                // count=2 → два кафе
		{100, min(100, totalMoscow)},          // count=100 → min(100, всего кафе)
	}
 
	for _, v := range requests {
		response := httptest.NewRecorder()
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", v.count)
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
 
		require.Equal(t, http.StatusOK, response.Code)
 
		body := strings.TrimSpace(response.Body.String())
 
		var got int
		if body == "" {
			got = 0
		} else {
			got = len(strings.Split(body, ","))
		}
 
		assert.Equal(t, v.want, got,
			"count=%d: ожидали %d кафе, получили %d", v.count, v.want, got)
	}
}
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
 
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0}, 
		{"кофе", 2},   
		{"вилка", 1},  
	}
 
	for _, v := range requests {
		response := httptest.NewRecorder()
		url := "/cafe?city=moscow&search=" + v.search
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)
 
		require.Equal(t, http.StatusOK, response.Code)
 
		body := strings.TrimSpace(response.Body.String())
 
		var cafes []string
		if body == "" {
			cafes = []string{}
		} else {
			cafes = strings.Split(body, ",")
		}
 
		assert.Equal(t, v.wantCount, len(cafes),
			"search=%q: ожидали %d кафе, получили %d", v.search, v.wantCount, len(cafes))
 
		for _, cafe := range cafes {
			assert.True(t,
				strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)),
				"кафе %q не содержит подстроку %q", cafe, v.search)
		}
	}
}