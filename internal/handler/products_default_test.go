package handler

import (
	"app/internal"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepositoryProducts is a mock implementation of RepositoryProducts
type MockRepositoryProducts struct {
	mock.Mock
}

func (m *MockRepositoryProducts) SearchProducts(query internal.ProductQuery) (map[int]internal.Product, error) {
	args := m.Called(query)
	return args.Get(0).(map[int]internal.Product), args.Error(1)
}

func TestNewProductsDefault(t *testing.T) {
	t.Run("should create ProductsDefault with repository", func(t *testing.T) {
		// Arrange
		mockRepo := &MockRepositoryProducts{}

		// Act
		handler := NewProductsDefault(mockRepo)

		// Assert
		assert.NotNil(t, handler)
		assert.Equal(t, mockRepo, handler.rp)
	})

	t.Run("should create ProductsDefault with nil repository", func(t *testing.T) {
		// Act
		handler := NewProductsDefault(nil)

		// Assert
		assert.NotNil(t, handler)
		assert.Nil(t, handler.rp)
	})
}

func TestProductsDefault_Get(t *testing.T) {
	testProducts := map[int]internal.Product{
		1: {
			Id: 1,
			ProductAttributes: internal.ProductAttributes{
				Description: "Laptop Gaming",
				Price:       1299.99,
				SellerId:    101,
			},
		},
		2: {
			Id: 2,
			ProductAttributes: internal.ProductAttributes{
				Description: "Wireless Mouse",
				Price:       29.99,
				SellerId:    102,
			},
		},
	}

	t.Run("should return all products when no query parameters", func(t *testing.T) {
		// Arrange
		mockRepo := &MockRepositoryProducts{}
		mockRepo.On("SearchProducts", internal.ProductQuery{}).Return(testProducts, nil)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", "/product", nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "success", response["message"])

		data := response["data"].(map[string]interface{})
		assert.Len(t, data, 2)

		// Verify product 1
		product1 := data["1"].(map[string]interface{})
		assert.Equal(t, float64(1), product1["id"])
		assert.Equal(t, "Laptop Gaming", product1["description"])
		assert.Equal(t, 1299.99, product1["price"])
		assert.Equal(t, float64(101), product1["seller_id"])

		// Verify product 2
		product2 := data["2"].(map[string]interface{})
		assert.Equal(t, float64(2), product2["id"])
		assert.Equal(t, "Wireless Mouse", product2["description"])
		assert.Equal(t, 29.99, product2["price"])
		assert.Equal(t, float64(102), product2["seller_id"])

		mockRepo.AssertExpectations(t)
	})

	t.Run("should return specific product when searching by valid ID", func(t *testing.T) {
		// Arrange
		productId := 1
		expectedProduct := map[int]internal.Product{
			1: testProducts[1],
		}

		mockRepo := &MockRepositoryProducts{}
		mockRepo.On("SearchProducts", internal.ProductQuery{Id: productId}).Return(expectedProduct, nil)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", fmt.Sprintf("/product?id=%d", productId), nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "success", response["message"])

		data := response["data"].(map[string]interface{})
		assert.Len(t, data, 1)

		product := data["1"].(map[string]interface{})
		assert.Equal(t, float64(1), product["id"])
		assert.Equal(t, "Laptop Gaming", product["description"])
		assert.Equal(t, 1299.99, product["price"])
		assert.Equal(t, float64(101), product["seller_id"])

		mockRepo.AssertExpectations(t)
	})

	t.Run("should return empty result when product not found", func(t *testing.T) {
		// Arrange
		productId := 999
		emptyResult := make(map[int]internal.Product)

		mockRepo := &MockRepositoryProducts{}
		mockRepo.On("SearchProducts", internal.ProductQuery{Id: productId}).Return(emptyResult, nil)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", fmt.Sprintf("/product?id=%d", productId), nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "success", response["message"])

		data := response["data"].(map[string]interface{})
		assert.Empty(t, data)

		mockRepo.AssertExpectations(t)
	})

	t.Run("should return bad request error when ID parameter is invalid", func(t *testing.T) {
		// Test cases for invalid ID parameters
		invalidIds := []string{
			"invalid",
			"abc",
			"12.5",
			"",
			"1a2",
			"!@#",
		}

		for _, invalidId := range invalidIds {
			t.Run(fmt.Sprintf("invalid ID: %s", invalidId), func(t *testing.T) {
				// Arrange
				mockRepo := &MockRepositoryProducts{}
				handler := NewProductsDefault(mockRepo)

				reqURL, _ := url.Parse("/product")
				params := url.Values{}
				params.Add("id", invalidId)
				reqURL.RawQuery = params.Encode()

				req, _ := http.NewRequest("GET", reqURL.String(), nil)
				rr := httptest.NewRecorder()

				// Act
				handlerFunc := handler.Get()
				handlerFunc(rr, req)

				// Assert
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

				var response map[string]interface{}
				err := json.Unmarshal(rr.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, "Bad Request", response["status"])
				assert.Equal(t, "invalid id", response["message"])

				// Repository should not be called for invalid parameters
				mockRepo.AssertExpectations(t)
			})
		}
	})

	t.Run("should return internal server error when repository fails", func(t *testing.T) {
		// Arrange
		mockRepo := &MockRepositoryProducts{}
		repoError := errors.New("database connection failed")
		mockRepo.On("SearchProducts", internal.ProductQuery{}).Return(map[int]internal.Product{}, repoError)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", "/product", nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "Internal Server Error", response["status"])
		assert.Equal(t, "internal error", response["message"])

		mockRepo.AssertExpectations(t)
	})

	t.Run("should return internal server error when repository fails with ID query", func(t *testing.T) {
		// Arrange
		productId := 1
		mockRepo := &MockRepositoryProducts{}
		repoError := errors.New("database timeout")
		mockRepo.On("SearchProducts", internal.ProductQuery{Id: productId}).Return(map[int]internal.Product{}, repoError)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", fmt.Sprintf("/product?id=%d", productId), nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, rr.Code)

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "Internal Server Error", response["status"])
		assert.Equal(t, "internal error", response["message"])

		mockRepo.AssertExpectations(t)
	})

	t.Run("should handle zero ID correctly", func(t *testing.T) {
		// Arrange
		mockRepo := &MockRepositoryProducts{}
		mockRepo.On("SearchProducts", internal.ProductQuery{Id: 0}).Return(testProducts, nil)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", "/product?id=0", nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "success", response["message"])

		mockRepo.AssertExpectations(t)
	})

	t.Run("should handle negative ID correctly", func(t *testing.T) {
		// Arrange
		negativeId := -1
		mockRepo := &MockRepositoryProducts{}
		mockRepo.On("SearchProducts", internal.ProductQuery{Id: negativeId}).Return(testProducts, nil)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", fmt.Sprintf("/product?id=%d", negativeId), nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "success", response["message"])

		mockRepo.AssertExpectations(t)
	})

	t.Run("should handle multiple query parameters correctly", func(t *testing.T) {
		// Arrange - only ID should be processed, other parameters ignored
		productId := 5
		mockRepo := &MockRepositoryProducts{}
		mockRepo.On("SearchProducts", internal.ProductQuery{Id: productId}).Return(map[int]internal.Product{}, nil)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", fmt.Sprintf("/product?id=%d&name=test&price=100", productId), nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("should handle large product dataset", func(t *testing.T) {
		// Arrange - create a large dataset
		largeDataset := make(map[int]internal.Product)
		for i := 1; i <= 1000; i++ {
			largeDataset[i] = internal.Product{
				Id: i,
				ProductAttributes: internal.ProductAttributes{
					Description: fmt.Sprintf("Product %d", i),
					Price:       float64(i) * 10.5,
					SellerId:    i % 100,
				},
			}
		}

		mockRepo := &MockRepositoryProducts{}
		mockRepo.On("SearchProducts", internal.ProductQuery{}).Return(largeDataset, nil)

		handler := NewProductsDefault(mockRepo)
		req, _ := http.NewRequest("GET", "/product", nil)
		rr := httptest.NewRecorder()

		// Act
		handlerFunc := handler.Get()
		handlerFunc(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)

		var response map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "success", response["message"])

		data := response["data"].(map[string]interface{})
		assert.Len(t, data, 1000)

		mockRepo.AssertExpectations(t)
	})
}

func TestProductsDefault_Get_Integration(t *testing.T) {
	t.Run("should maintain consistent response format across different scenarios", func(t *testing.T) {
		testCases := []struct {
			name           string
			url            string
			mockSetup      func(*MockRepositoryProducts)
			expectedStatus int
		}{
			{
				name: "successful request with data",
				url:  "/product",
				mockSetup: func(m *MockRepositoryProducts) {
					m.On("SearchProducts", internal.ProductQuery{}).Return(map[int]internal.Product{
						1: {Id: 1, ProductAttributes: internal.ProductAttributes{Description: "Test", Price: 10.0, SellerId: 1}},
					}, nil)
				},
				expectedStatus: http.StatusOK,
			},
			{
				name: "successful request with no data",
				url:  "/product?id=999",
				mockSetup: func(m *MockRepositoryProducts) {
					m.On("SearchProducts", internal.ProductQuery{Id: 999}).Return(map[int]internal.Product{}, nil)
				},
				expectedStatus: http.StatusOK,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				// Arrange
				mockRepo := &MockRepositoryProducts{}
				tc.mockSetup(mockRepo)

				handler := NewProductsDefault(mockRepo)
				req, _ := http.NewRequest("GET", tc.url, nil)
				rr := httptest.NewRecorder()

				// Act
				handlerFunc := handler.Get()
				handlerFunc(rr, req)

				// Assert
				assert.Equal(t, tc.expectedStatus, rr.Code)

				if tc.expectedStatus == http.StatusOK {
					var response map[string]interface{}
					err := json.Unmarshal(rr.Body.Bytes(), &response)
					assert.NoError(t, err)
					assert.Contains(t, response, "message")
					assert.Contains(t, response, "data")
				}

				mockRepo.AssertExpectations(t)
			})
		}
	})
}
